package workspaces

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joshuagrant/cockpit/internal/state"
	"github.com/joshuagrant/cockpit/internal/targets"
	"github.com/joshuagrant/cockpit/internal/templates"
	"github.com/joshuagrant/cockpit/internal/tmux"
	"github.com/joshuagrant/cockpit/pkg/models"
)

// Service orchestrates config, SQLite, and the tmux adapter for workspace open/resume/inspect.
type Service struct {
	Bundle *models.Bundle
	St     *state.Store
	TC     *tmux.Client
	// Pfx is [models.Global.Tmux.SessionPrefix] (e.g. "blackframe")
	Pfx string
}

// NewService wraps dependencies; SessionPrefix is taken from bundle (default "blackframe" already applied in config).
func NewService(b *models.Bundle, st *state.Store, tc *tmux.Client) *Service {
	if b == nil {
		return nil
	}
	p := b.Global.Tmux.SessionPrefix
	if p == "" {
		p = "blackframe"
	}
	return &Service{Bundle: b, St: st, TC: tc, Pfx: p}
}

// OpenByName opens from a **template id** in YAML, or from a persisted **workspace id** in SQLite.
// For a template, targetType/targetID may be inferred; pass empty type only when the template has a single [WorkspaceTemplate.TargetTypes] entry.
func (s *Service) OpenByName(ctx context.Context, name, targetTypeS, targetID string) (summary string, err error) {
	if s.St == nil || s.TC == nil {
		return "", fmt.Errorf("workspace: store and tmux client are required")
	}
	w, e := s.St.GetWorkspace(ctx, name)
	if e == nil {
		resLine := fmt.Sprintf("Resolved: persisted workspace id %q (template_id=%q, target=%s/%s).", w.ID, w.TemplateID, w.TargetType, w.TargetID)
		ok, e0 := s.TC.HasSession(ctx, w.TmuxSession)
		if e0 != nil {
			return "", e0
		}
		if ok {
			_ = s.stampAttach(ctx, w)
			return resLine + "\n" + fmt.Sprintf("Workspace %q is already up as tmux session %q. Attach: tmux attach -t %s (no relaunch)", w.ID, w.TmuxSession, w.TmuxSession), nil
		}
		msg, err := s.reopenExisting(ctx, w)
		if err != nil {
			return "", err
		}
		return resLine + "\n" + msg, nil
	}
	if !errors.Is(e, state.ErrNotFound) {
		return "", e
	}
	// not a workspace id — resolve template (precedence: DB row id → logical id → bundle); workspace id was checked above
	ir, res, err := templates.ResolveTemplateIR(ctx, s.St, s.Bundle, name)
	if err != nil {
		return "", fmt.Errorf("open: %q is not a known workspace id and not a template: %w", name, err)
	}
	tt, err := resolveTypeFlagsIR(ir, targetTypeS, targetID)
	if err != nil {
		return "", err
	}
	if targetID == "" {
		return "", fmt.Errorf("open: --target-id is required (target type: %q)", string(tt))
	}
	msg, err := s.openNewFromTemplate(ctx, ir, tt, targetID)
	if err != nil {
		return "", err
	}
	return res.OperatorLine() + "\n" + msg, nil
}

func resolveTypeFlagsIR(ir *templates.IR, ttype, tid string) (targets.Kind, error) {
	if ttype == "" {
		if tid == "" {
			return "", fmt.Errorf("no target: pass --target-id; add --target-type if the template allows multiple")
		}
		return targets.InferTargetKinds(ir.TargetKinds, ir.ID)
	}
	return targets.ParseKind(ttype)
}

func (s *Service) openNewFromTemplate(ctx context.Context, ir *templates.IR, kind targets.Kind, tid string) (string, error) {
	if !s.TC.IsAvailable() {
		return "", fmt.Errorf("tmux: not on PATH; cannot open workspace")
	}
	ref, err := targets.FromBundle(*s.Bundle, kind, tid)
	if err != nil {
		return "", err
	}
	// one row per (template+target) — see unique index
	wrow, e := s.St.GetWorkspaceByTemplateTarget(ctx, ir.ID, string(kind), tid)
	if e == nil {
		// already opened — if session up, return; if down, repair
		ok, e1 := s.TC.HasSession(ctx, wrow.TmuxSession)
		if e1 != nil {
			return "", e1
		}
		if ok {
			_ = s.stampAttach(ctx, wrow)
			_ = s.St.AddWorkspaceEvent(ctx, wrow.ID, "open_skip", "session already present")
			return fmt.Sprintf("Workspace %q already has tmux session %q. Attach: tmux attach -t %s", wrow.ID, wrow.TmuxSession, wrow.TmuxSession), nil
		}
		return s.reopenExisting(ctx, wrow)
	}
	if e != nil && !errors.Is(e, state.ErrNotFound) {
		return "", e
	}
	// new row
	return s.createAndLaunch(ctx, ir, ref, kind, tid)
}

func (s *Service) createAndLaunch(ctx context.Context, ir *templates.IR, ref targets.Ref, kind targets.Kind, tid string) (string, error) {
	shell := s.Bundle.Global.App.DefaultShell
	if shell == "" {
		shell = "/bin/bash"
	}
	d := targets.NewData(ref, shell)
	if err := ValidateIRTargets(ir, string(kind)); err != nil {
		return "", err
	}
	wid, err := s.allocateWorkspaceID(ctx, ir, string(kind), tid)
	if err != nil {
		return "", err
	}
	sess := SessionName(s.Pfx, wid)
	wdir, err := s.workDirFor(ref, kind, tid)
	if err != nil {
		return "", err
	}
	plan, err := BuildPlanFromIR(s.Bundle, s.Pfx, ir, wid, sess, wdir, kind, tid, ref.Label, d)
	if err != nil {
		return "", err
	}
	placed, err := ApplyPlan(ctx, s.TC, plan)
	if err != nil {
		return "", err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	ws := state.Workspace{
		ID:          wid,
		Name:        ir.Label,
		TemplateID:  ir.ID,
		TargetType:  string(kind),
		TargetID:    tid,
		TmuxSession: plan.TmuxSession,
		Status:      state.StatusActive,
		CreatedAt:   now, UpdatedAt: now,
	}
	if err := s.St.CreateWorkspace(ctx, ws); err != nil {
		_ = s.TC.KillSession(ctx, plan.TmuxSession)
		return "", fmt.Errorf("open: could not record workspace: %w", err)
	}
	if e := s.persistPanes(ctx, plan.WorkspaceID, string(kind), tid, placed, now); e != nil {
		_ = s.TC.KillSession(ctx, plan.TmuxSession)
		return "", e
	}
	_ = s.St.AddWorkspaceEvent(ctx, wid, "opened", plan.TmuxSession)
	return fmt.Sprintf("Opened workspace %q as tmux session %q (layout %d windows, %d panes). Attach: tmux attach -t %s",
		wid, plan.TmuxSession, len(plan.WindowOrders), len(placed), plan.TmuxSession), nil
}

// ValidateIRTargets checks that the resolved target type is allowed by the template IR.
func ValidateIRTargets(ir *templates.IR, want string) error {
	allowed := false
	for _, x := range ir.TargetKinds {
		if x == want {
			allowed = true
		}
	}
	if !allowed {
		return fmt.Errorf("template %q does not list target type %q in target_kinds", ir.ID, want)
	}
	return nil
}

func (s *Service) allocateWorkspaceID(ctx context.Context, ir *templates.IR, ttype, tid string) (string, error) {
	base := BuildBaseWorkspaceID(ir.ID, ttype, tid)
	exists, err := s.St.WorkspaceIDExists(ctx, base)
	if err != nil {
		return "", err
	}
	if !exists {
		return base, nil
	}
	for n := 2; n < 200; n++ {
		cand := fmt.Sprintf("%s-%d", base, n)
		exists, err = s.St.WorkspaceIDExists(ctx, cand)
		if err != nil {
			return "", err
		}
		if !exists {
			return cand, nil
		}
	}
	return "", fmt.Errorf("allocate workspace id: could not find a free id for base %q", base)
}

func (s *Service) workDirFor(r targets.Ref, k targets.Kind, _ string) (string, error) {
	if k == targets.Project && r.Project != nil && r.Project.Path != "" {
		return r.Project.Path, nil
	}
	home, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	return home, nil
}

// reopenExisting rebuilds tmux state from a stored workspace row. Never called by "resume" alone; used by
// `open` when a session is missing, or by open when passed a stored workspace id.
func (s *Service) reopenExisting(ctx context.Context, w state.Workspace) (string, error) {
	if !s.TC.IsAvailable() {
		return "", fmt.Errorf("tmux: not on PATH")
	}
	ir, res, err := templates.ResolveTemplateIR(ctx, s.St, s.Bundle, w.TemplateID)
	if err != nil {
		return "", err
	}
	kind, err := targets.ParseKind(w.TargetType)
	if err != nil {
		return "", err
	}
	if err := ValidateIRTargets(ir, w.TargetType); err != nil {
		return "", err
	}
	ref, err := targets.FromBundle(*s.Bundle, kind, w.TargetID)
	if err != nil {
		return "", err
	}
	shell := s.Bundle.Global.App.DefaultShell
	if shell == "" {
		shell = "/bin/bash"
	}
	d := targets.NewData(ref, shell)
	wdir, err := s.workDirFor(ref, kind, w.TargetID)
	if err != nil {
		return "", err
	}
	plan, err := BuildPlanFromIR(s.Bundle, s.Pfx, ir, w.ID, w.TmuxSession, wdir, kind, w.TargetID, ref.Label, d)
	if err != nil {
		return "", err
	}
	if e := s.St.DeletePaneBindingsByWorkspace(ctx, w.ID); e != nil {
		return "", e
	}
	now := time.Now().UTC().Format(time.RFC3339)
	placed, err := RepairSamePlan(ctx, s.TC, plan)
	if err != nil {
		_ = s.St.UpdateWorkspaceStatus(ctx, w.ID, state.StatusStale, now)
		return "", err
	}
	_ = s.St.UpdateWorkspaceStatus(ctx, w.ID, state.StatusActive, now)
	if e := s.persistPanes(ctx, w.ID, w.TargetType, w.TargetID, placed, now); e != nil {
		return "", e
	}
	_ = s.St.AddWorkspaceEvent(ctx, w.ID, "reopened", plan.TmuxSession)
	return res.OperatorLine() + "\n" + fmt.Sprintf("Rebuilt tmux for workspace %q: session %q, %d panes. Attach: tmux attach -t %s", w.ID, w.TmuxSession, len(placed), w.TmuxSession), nil
}

func (s *Service) persistPanes(ctx context.Context, wID, tt, tid string, placed []PlacedPane, when string) error {
	ttPtr := &tt
	tidPtr := &tid
	for _, p := range placed {
		cmd := p.Command
		pb := state.PaneBinding{
			WorkspaceID:  wID,
			TmuxWindowID: p.TmuxWindowID,
			TmuxPaneID:   p.TmuxPaneID,
			ToolID:       p.ToolID,
			TargetType:   ttPtr, TargetID: tidPtr, Command: &cmd,
			Status:    state.PaneStatusOK,
			CreatedAt: when, UpdatedAt: when,
		}
		if _, err := s.St.InsertPaneBinding(ctx, pb); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) stampAttach(ctx context.Context, w state.Workspace) error {
	now := time.Now().UTC().Format(time.RFC3339)
	return s.St.TouchLastAttached(ctx, w.ID, now, now)
}

// ResumeWorkspace records last attach time if the tmux session is present; if not, marks [state.StatusStale].
func (s *Service) ResumeWorkspace(ctx context.Context, id string) (string, error) {
	w, err := s.St.GetWorkspace(ctx, id)
	if err != nil {
		return "", err
	}
	if !s.TC.IsAvailable() {
		return "", fmt.Errorf("tmux: not on PATH; cannot check session for resume")
	}
	ex, e := s.TC.HasSession(ctx, w.TmuxSession)
	if e != nil {
		return "", e
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if ex {
		_ = s.stampAttach(ctx, w)
		_ = s.St.AddWorkspaceEvent(ctx, w.ID, "resume_attached", w.TmuxSession)
		return fmt.Sprintf("Session %q is present. You can attach: tmux attach -t %s (workspace id: %q)", w.TmuxSession, w.TmuxSession, w.ID), nil
	}
	_ = s.St.UpdateWorkspaceStatus(ctx, w.ID, state.StatusStale, now)
	_ = s.St.AddWorkspaceEvent(ctx, w.ID, "resume_stale", "no tmux session; not recreated automatically. Use: blackframe open workspace <template> --target-type ... to rebuild, or: open with workspace id")
	return "", fmt.Errorf("workspace %q is recorded, but tmux has no session %q (status set to %s). `resume` does not create sessions; use `open` with a template or stored workspace id to relaunch, or: tmux attach will fail", w.ID, w.TmuxSession, state.StatusStale)
}

// ListText returns a human listing of all workspaces.
func (s *Service) ListText(ctx context.Context) (string, error) {
	rows, err := s.St.ListWorkspaces(ctx)
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "No workspaces in the database yet. Use `open workspace` to create one.\n", nil
	}
	var b strings.Builder
	_, _ = b.WriteString("WORKSPACE ID          STATUS  TMUX SESSION         TEMPLATE      TARGET\n")
	for _, h := range rows {
		tt := h.TargetType + " " + h.TargetID
		_, _ = b.WriteString(fmt.Sprintf("  %-20s  %-6s  %-20s  %-10s  %s\n", h.ID, h.Status, h.TmuxSession, h.TemplateID, tt))
	}
	return b.String(), nil
}

// InspectText prints workspace, tmux, and panes, and whether the session exists.
func (s *Service) InspectText(ctx context.Context, id string) (string, error) {
	w, err := s.St.GetWorkspace(ctx, id)
	if err != nil {
		return "", err
	}
	pb, e := s.St.ListPaneBindingsByWorkspace(ctx, id)
	if e != nil {
		return "", e
	}
	ex, e2 := s.TC.HasSession(ctx, w.TmuxSession)
	if e2 != nil {
		ex = false
	}
	var t strings.Builder
	_, _ = t.WriteString(fmt.Sprintf("id:         %s\n", w.ID))
	_, _ = t.WriteString(fmt.Sprintf("name:       %s\n", w.Name))
	_, _ = t.WriteString(fmt.Sprintf("template:   %s\n", w.TemplateID))
	_, _ = t.WriteString(fmt.Sprintf("target:     %s / %s\n", w.TargetType, w.TargetID))
	_, _ = t.WriteString(fmt.Sprintf("tmux:       %s\n", w.TmuxSession))
	_, _ = t.WriteString(fmt.Sprintf("status:     %s\n", w.Status))
	if ex {
		_, _ = t.WriteString("tmux:       session exists on the server (HasSession: yes)\n\n")
	} else {
		_, _ = t.WriteString("tmux:       session is missing (HasSession: no)\n\n")
	}
	_, _ = t.WriteString("pane bindings:\n")
	for _, p := range pb {
		c := ""
		if p.Command != nil {
			c = *p.Command
		}
		if len(c) > 100 {
			c = c[:97] + "..."
		}
		_, _ = t.WriteString(fmt.Sprintf("  - window %s pane %s tool %s: %q\n", p.TmuxWindowID, p.TmuxPaneID, p.ToolID, c))
	}
	return t.String(), nil
}
