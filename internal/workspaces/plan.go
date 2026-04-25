package workspaces

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/joshuagrant/cockpit/internal/targets"
	"github.com/joshuagrant/cockpit/internal/templates"
	"github.com/joshuagrant/cockpit/internal/tmux"
	"github.com/joshuagrant/cockpit/pkg/models"
)

// LaunchPlan is a fully expanded run plan for a tmux-backed workspace (one session, ordered windows, ordered panes).
// Unsupported split keywords fail during planning, not in tmux.
type LaunchPlan struct {
	// WorkspaceID is the stable, persisted id (e.g. cluster-triage-cluster-homelab-2 for collision)
	WorkspaceID  string
	TmuxSession  string
	WorkDir      string
	HostLabel    string
	TemplateID   string
	TargetType   string
	TargetID     string
	WindowOrders []WindowPlan
}

// WindowPlan groups panes for a single tmux window, in user order: window name, first pane, then split chain.
type WindowPlan struct {
	Name  string
	Index int
	Panes []PaneStep
	Focus bool
}

// PaneStep is one step in a split chain. For i==0, Split is ignored. For i>0, DefaultSplit is "bottom" if the template omits "split:".
type PaneStep struct {
	IndexInWindow   int
	ToolID          string
	RenderedCommand string
	Split           string // "right" | "bottom" | (future: "left" | "top" — currently rejected if unsupported)
	TmuxSplit       tmux.Split
}

// BuildPlan validates the template, renders commands, and fills split directions. kind/id identify the target.
// Config-backed templates are converted to Template IR first so planning has a single path.
func BuildPlan(
	b *models.Bundle,
	prefix string,
	t *models.WorkspaceTemplate,
	workspaceID, tmuxSession, workdir string,
	kind targets.Kind,
	tid, hostLabel string,
	d *targets.Data,
) (*LaunchPlan, error) {
	if t == nil {
		return nil, fmt.Errorf("BuildPlan: nil template")
	}
	ir, err := templates.FromWorkspaceTemplate(t)
	if err != nil {
		return nil, err
	}
	return BuildPlanFromIR(b, prefix, ir, workspaceID, tmuxSession, workdir, kind, tid, hostLabel, d)
}

// BuildPlanFromIR expands a normalized template IR into a launch plan (single execution path for config + DB templates).
func BuildPlanFromIR(
	b *models.Bundle,
	prefix string,
	ir *templates.IR,
	workspaceID, tmuxSession, workdir string,
	kind targets.Kind,
	tid, hostLabel string,
	d *targets.Data,
) (*LaunchPlan, error) {
	if ir == nil {
		return nil, fmt.Errorf("BuildPlanFromIR: nil IR")
	}
	if len(ir.Windows) == 0 {
		return nil, fmt.Errorf("template %q has no windows", ir.ID)
	}
	plan := &LaunchPlan{
		WorkspaceID: workspaceID, TmuxSession: tmuxSession, WorkDir: workdir, HostLabel: hostLabel,
		TemplateID: ir.ID, TargetType: string(kind), TargetID: tid,
	}
	for wi, win := range ir.Windows {
		if strings.TrimSpace(win.Name) == "" {
			return nil, fmt.Errorf("template %q window %d: name is required", ir.ID, wi)
		}
		if len(win.Panes) == 0 {
			return nil, fmt.Errorf("template %q window %q: no panes", ir.ID, win.Name)
		}
		wp := WindowPlan{Name: win.Name, Index: wi, Panes: nil, Focus: win.Focus}
		for pi, p := range win.Panes {
			pt := p.ToPaneTemplate()
			if strings.TrimSpace(pt.Tool) == "" && strings.TrimSpace(pt.Command) == "" {
				return nil, fmt.Errorf("template %q window %q pane %d: tool or command is required", ir.ID, win.Name, pi)
			}
			line, err := RenderPaneCommand(b, pt, d)
			if err != nil {
				return nil, fmt.Errorf("template %q window %q pane %d: %w", ir.ID, win.Name, pi, err)
			}
			envRendered, err := renderPaneEnv(p.Env, d)
			if err != nil {
				return nil, fmt.Errorf("template %q window %q pane %d: %w", ir.ID, win.Name, pi, err)
			}
			line = applyEnvPrefix(envRendered, line)
			if strings.TrimSpace(line) == "" {
				return nil, fmt.Errorf("template %q window %q pane %d: empty resolved command (tool %q)", ir.ID, win.Name, pi, p.Tool)
			}
			toolID := strings.TrimSpace(p.Tool)
			if toolID == "" {
				toolID = "_command"
			}
			split := strings.ToLower(strings.TrimSpace(p.Split))
			if split == "" && pi > 0 {
				split = "bottom"
			}
			sdir, tdir, e := mapSplitDirection(split, pi)
			if e != nil {
				return nil, fmt.Errorf("template %q window %q pane %d: %w", ir.ID, win.Name, pi, e)
			}
			wp.Panes = append(wp.Panes, PaneStep{IndexInWindow: pi, ToolID: toolID, RenderedCommand: line, Split: sdir, TmuxSplit: tdir})
		}
		plan.WindowOrders = append(plan.WindowOrders, wp)
	}
	_ = prefix
	return plan, nil
}

func applyEnvPrefix(env map[string]string, cmd string) string {
	if len(env) == 0 {
		return cmd
	}
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("export %s=%s", k, strconv.Quote(env[k])))
	}
	return strings.Join(parts, " && ") + " && " + cmd
}

func mapSplitDirection(raw string, paneIndex int) (name string, dir tmux.Split, err error) {
	if paneIndex == 0 {
		if raw == "" {
			return "", 0, nil
		}
		return raw, 0, fmt.Errorf("the first pane in a window must not have split: (got %q)", raw)
	}
	if raw == "" {
		// set by caller as "bottom" default
		return "bottom", tmux.SplitVertical, nil
	}
	switch raw {
	case "right":
		return "right", tmux.SplitHorizontal, nil
	case "bottom", "down":
		return "bottom", tmux.SplitVertical, nil
	case "left", "top", "up":
		return "", 0, fmt.Errorf("split %q is not supported in this release (supported: right, bottom); open an issue or extend internal/workspaces/plan.go", raw)
	default:
		return "", 0, fmt.Errorf("unknown split keyword %q", raw)
	}
}
