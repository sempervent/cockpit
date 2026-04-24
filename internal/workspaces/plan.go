package workspaces

import (
	"fmt"
	"strings"

	"github.com/joshuagrant/cockpit/internal/targets"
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
	if len(t.Windows) == 0 {
		return nil, fmt.Errorf("template %q has no windows", t.ID)
	}
	plan := &LaunchPlan{
		WorkspaceID: workspaceID, TmuxSession: tmuxSession, WorkDir: workdir, HostLabel: hostLabel,
		TemplateID: t.ID, TargetType: string(kind), TargetID: tid,
	}
	for wi, win := range t.Windows {
		if strings.TrimSpace(win.Name) == "" {
			return nil, fmt.Errorf("template %q window %d: name is required", t.ID, wi)
		}
		if len(win.Panes) == 0 {
			return nil, fmt.Errorf("template %q window %q: no panes", t.ID, win.Name)
		}
		wp := WindowPlan{Name: win.Name, Index: wi, Panes: nil, Focus: win.Focus != nil && *win.Focus}
		for pi, p := range win.Panes {
			if strings.TrimSpace(p.Tool) == "" {
				return nil, fmt.Errorf("template %q window %q pane %d: tool is required", t.ID, win.Name, pi)
			}
			line, err := RenderPaneCommand(b, p, d)
			if err != nil {
				return nil, fmt.Errorf("template %q window %q pane %d: %w", t.ID, win.Name, pi, err)
			}
			if strings.TrimSpace(line) == "" {
				return nil, fmt.Errorf("template %q window %q pane %d: empty resolved command (tool %q)", t.ID, win.Name, pi, p.Tool)
			}
			split := strings.ToLower(strings.TrimSpace(p.Split))
			if split == "" && pi > 0 {
				split = "bottom"
			}
			sdir, tdir, e := mapSplitDirection(split, pi)
			if e != nil {
				return nil, fmt.Errorf("template %q window %q pane %d: %w", t.ID, win.Name, pi, e)
			}
			wp.Panes = append(wp.Panes, PaneStep{IndexInWindow: pi, ToolID: p.Tool, RenderedCommand: line, Split: sdir, TmuxSplit: tdir})
		}
		plan.WindowOrders = append(plan.WindowOrders, wp)
	}
	_ = prefix
	return plan, nil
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
