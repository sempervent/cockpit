package inspect

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/joshuagrant/cockpit/internal/state"
	"github.com/joshuagrant/cockpit/internal/targets"
	"github.com/joshuagrant/cockpit/internal/tmux"
	"github.com/joshuagrant/cockpit/internal/workspaces"
	"github.com/joshuagrant/cockpit/pkg/models"
)

// MarkWorkspaceStaleIfGone sets [state.StatusStale] and stale_reason when tmux has no such session. Refuses if the session still exists.
func (e *Engine) MarkWorkspaceStaleIfGone(ctx context.Context, id, reason string) error {
	if e.St == nil || e.TC == nil {
		return fmt.Errorf("repair: store and tmux required")
	}
	if !e.TC.IsAvailable() {
		return fmt.Errorf("repair: tmux not available")
	}
	w, err := e.St.GetWorkspace(ctx, id)
	if err != nil {
		return err
	}
	ok, err := e.TC.HasSession(ctx, w.TmuxSession)
	if err != nil {
		return err
	}
	if ok {
		return fmt.Errorf("repair: tmux still has session %q — not marking stale (refusing to record a lie). Kill the session first if you really mean it", w.TmuxSession)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if reason == "" {
		reason = "tmux session missing (blackframe repair --mark-stale)"
	}
	if err := e.St.MarkWorkspaceStaleForMissingSession(ctx, id, now, reason); err != nil {
		return err
	}
	return e.St.AddWorkspaceEvent(ctx, id, "repair_mark_stale", reason)
}

// TryRebindIfSameShape rewrites [pane_bindings] tmux window/pane ids to match [tmux.LiveSession.FlatPanesInSessionOrder]
// when the live session has the same window and pane *counts* as the current template+target [workspaces.LaunchPlan].
// It refuses on any mismatch, missing session, or if layout cannot be proven to match the plan.
func (e *Engine) TryRebindIfSameShape(ctx context.Context, id string) (string, error) {
	if e.St == nil || e.TC == nil || e.Bundle == nil {
		return "", fmt.Errorf("repair: rebind needs store, config bundle, and tmux")
	}
	if !e.TC.IsAvailable() {
		return "", fmt.Errorf("repair: tmux not available")
	}
	w, err := e.St.GetWorkspace(ctx, id)
	if err != nil {
		return "", err
	}
	t, err := workspaces.FindTemplate(e.Bundle, w.TemplateID)
	if err != nil {
		return "", err
	}
	if err := validateTemplateTarget(t, w.TargetType); err != nil {
		return "", err
	}
	kind, err := targets.ParseKind(w.TargetType)
	if err != nil {
		return "", err
	}
	ref, err := targets.FromBundle(*e.Bundle, kind, w.TargetID)
	if err != nil {
		return "", err
	}
	shell := e.Bundle.Global.App.DefaultShell
	if shell == "" {
		shell = "/bin/bash"
	}
	d := targets.NewData(ref, shell)
	wdir, err := workDirForRebind(ref, kind)
	if err != nil {
		return "", err
	}
	plan, err := workspaces.BuildPlan(e.Bundle, e.Pfx, t, w.ID, w.TmuxSession, wdir, kind, w.TargetID, ref.Label, d)
	if err != nil {
		return "", err
	}
	ok, err := e.TC.HasSession(ctx, w.TmuxSession)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("repair: rebind refused: tmux session %q is missing; use `open` to rebuild, not rebind", w.TmuxSession)
	}
	live, err := e.TC.ListLiveSession(ctx, w.TmuxSession)
	if err != nil {
		return "", err
	}
	if err := liveMatchesPlan(&live, plan); err != nil {
		return "", fmt.Errorf("repair: rebind refused: %w", err)
	}
	flat := live.FlatPanesInSessionOrder()
	binds, err := e.St.ListPaneBindingsByWorkspace(ctx, id)
	if err != nil {
		return "", err
	}
	if len(flat) != len(binds) {
		return "", fmt.Errorf("repair: rebind refused: %d live panes != %d sqlite rows (try `open` to relaunch)", len(flat), len(binds))
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for i := range binds {
		p := flat[i]
		winID := p.WindowIndex
		if err := e.St.UpdatePaneBindingTmuxTarget(ctx, binds[i].ID, winID, p.PaneID, state.PaneStatusOK, now); err != nil {
			return "", err
		}
	}
	note := fmt.Sprintf("rebound %d pane target ids to live session %q (plan shape matched template %s)", len(binds), w.TmuxSession, t.ID)
	if err := e.St.SetWorkspaceStatusActiveWithNote(ctx, id, now, now, note); err != nil {
		return "", err
	}
	_ = e.St.AddWorkspaceEvent(ctx, id, "repair_rebind", note)
	return note, nil
}

func validateTemplateTarget(t *models.WorkspaceTemplate, want string) error {
	allowed := false
	for _, x := range t.TargetTypes {
		if x == want {
			allowed = true
		}
	}
	if !allowed {
		return fmt.Errorf("template %q does not list target type %q in target_types", t.ID, want)
	}
	return nil
}

func workDirForRebind(ref targets.Ref, k targets.Kind) (string, error) {
	if k == targets.Project && ref.Project != nil && ref.Project.Path != "" {
		return ref.Project.Path, nil
	}
	home, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	return home, nil
}

func liveMatchesPlan(live *tmux.LiveSession, plan *workspaces.LaunchPlan) error {
	if live == nil || plan == nil {
		return fmt.Errorf("nil live or plan")
	}
	if len(live.Windows) != len(plan.WindowOrders) {
		return fmt.Errorf("window count: live %d != plan %d (rename/reorder in tmux?)", len(live.Windows), len(plan.WindowOrders))
	}
	// same window count: compare sorted-by-index window list to plan order
	// plan order is template order; live order should match after sort by index
	ww := append([]tmux.LiveWindow(nil), live.Windows...)
	sortWindowsByIndex(ww)
	for i := range plan.WindowOrders {
		if i >= len(ww) {
			return fmt.Errorf("window index out of range")
		}
		np := len(ww[i].Panes)
		ne := len(plan.WindowOrders[i].Panes)
		if np != ne {
			return fmt.Errorf("window %d: %d live panes != %d plan panes", i, np, ne)
		}
	}
	return nil
}

func sortWindowsByIndex(ww []tmux.LiveWindow) {
	sort.Slice(ww, func(i, j int) bool { return windowIdxLess(ww[i].WindowIndex, ww[j].WindowIndex) })
}

func windowIdxLess(a, b string) bool {
	ai, e1 := strconv.Atoi(a)
	bi, e2 := strconv.Atoi(b)
	if e1 == nil && e2 == nil {
		return ai < bi
	}
	return a < b
}

// ListOrphanSessionNames returns tmux session names with the app prefix that are not in [knownTmuxFromDB].
func (e *Engine) ListOrphanSessionNames(ctx context.Context) ([]string, error) {
	if e.St == nil {
		return nil, fmt.Errorf("no state store")
	}
	if e.TC == nil || !e.TC.IsAvailable() {
		return nil, fmt.Errorf("tmux not available")
	}
	rows, err := e.St.ListWorkspaces(ctx)
	if err != nil {
		return nil, err
	}
	known := make(map[string]struct{}, len(rows))
	for _, w := range rows {
		known[w.TmuxSession] = struct{}{}
	}
	slist, err := e.TC.ListSessions(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, s := range slist {
		if s.Name == "" {
			continue
		}
		if !tmux.IsBlackframeManagedSession(s.Name, e.Pfx) {
			continue
		}
		if _, ok := known[s.Name]; !ok {
			out = append(out, s.Name)
		}
	}
	return out, nil
}

// KillOrphanSession runs [tmux.Client.KillSession] for a session that is prefix-managed and not in SQLite. Caller must pass the exact name.
func (e *Engine) KillOrphanSession(ctx context.Context, exactSessionName string) error {
	if e.St == nil {
		return fmt.Errorf("no state store")
	}
	if e.TC == nil || !e.TC.IsAvailable() {
		return fmt.Errorf("tmux not available")
	}
	if !tmux.IsBlackframeManagedSession(exactSessionName, e.Pfx) {
		return fmt.Errorf("refuse: %q is not a blackframe-managed session name (expected prefix %q-)", exactSessionName, e.Pfx)
	}
	rows, err := e.St.ListWorkspaces(ctx)
	if err != nil {
		return err
	}
	for _, w := range rows {
		if w.TmuxSession == exactSessionName {
			return fmt.Errorf("refuse: session %q is still bound to workspace %q in sqlite", exactSessionName, w.ID)
		}
	}
	orph, err := e.ListOrphanSessionNames(ctx)
	if err != nil {
		return err
	}
	found := false
	for _, s := range orph {
		if s == exactSessionName {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("refuse: %q is not in the current orphan list (re-run `repair orphan-sessions --list`); no kill", exactSessionName)
	}
	return e.TC.KillSession(ctx, exactSessionName)
}
