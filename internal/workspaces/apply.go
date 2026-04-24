package workspaces

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	"github.com/joshuagrant/cockpit/internal/tmux"
)

// PlacedPane is one tmux pane with our tool + rendered command.
type PlacedPane struct {
	TmuxWindowID string
	TmuxPaneID   string
	ToolID       string
	Command      string
}

// ApplyPlan creates a detached [LaunchPlan.TmuxSession] and all windows/panes. Fails if the session name is already in use.
func ApplyPlan(ctx context.Context, tc *tmux.Client, p *LaunchPlan) ([]PlacedPane, error) {
	if ok, e := tc.HasSession(ctx, p.TmuxSession); e != nil {
		return nil, e
	} else if ok {
		return nil, fmt.Errorf("tmux: session %q already exists; kill that session first if you intend to rebuild the layout", p.TmuxSession)
	}
	if len(p.WindowOrders) < 1 {
		return nil, fmt.Errorf("plan: no windows")
	}
	var out []PlacedPane
	w0 := p.WindowOrders[0]
	if err := tc.NewSessionWith(ctx, p.TmuxSession, w0.Name, p.WorkDir, w0.Panes[0].RenderedCommand); err != nil {
		return nil, err
	}
	_, rows, e := runPaneChain(ctx, tc, p, p.TmuxSession, 0, w0)
	if e != nil {
		return rows, e
	}
	out = append(out, rows...)
	for wi := 1; wi < len(p.WindowOrders); wi++ {
		w := p.WindowOrders[wi]
		if err := tc.NewWindowInSession(ctx, p.TmuxSession, w.Name, p.WorkDir, w.Panes[0].RenderedCommand); err != nil {
			return out, err
		}
		_, rows2, e2 := runPaneChain(ctx, tc, p, p.TmuxSession, wi, w)
		if e2 != nil {
			return append(out, rows2...), e2
		}
		out = append(out, rows2...)
	}
	// best-effort: focus
	for _, wn := range p.WindowOrders {
		if wn.Focus {
			_ = tc.SelectWindow(ctx, p.TmuxSession, strconv.Itoa(wn.Index))
			break
		}
	}
	return out, nil
}

// runPaneChain returns (lastPaneID, placed rows for all panes in the window, err).
// The first pane is already materialised by new-session (wi==0) or new-window (wi>0) before this runs.
func runPaneChain(
	ctx context.Context, tc *tmux.Client, plan *LaunchPlan, session string, widx int, w WindowPlan,
) (string, []PlacedPane, error) {
	// Resolving the window with list-windows first avoids ambiguous -t for detached / non-TTY use.
	windows, e := tc.ListWindows(ctx, session)
	if e != nil {
		return "", nil, fmt.Errorf("list-windows: %w", e)
	}
	if widx >= len(windows) {
		return "", nil, fmt.Errorf("window index %d not in session (have %d windows)", widx, len(windows))
	}
	// e.g. session:@0  or session:0 — index from tmux is a stable handle
	wID := windows[widx].Index
	winT := session + ":" + wID
	first, err := firstPaneInWindow(ctx, tc, winT, w.Panes[0])
	if err != nil {
		return "", nil, err
	}
	out := []PlacedPane{first}
	last := first.TmuxPaneID
	for i := 1; i < len(w.Panes); i++ {
		st := w.Panes[i]
		np, row, err2 := doSplitToPaneRow(ctx, tc, plan.WorkDir, winT, last, st)
		if err2 != nil {
			return last, out, err2
		}
		out = append(out, row)
		last = np
	}
	return last, out, nil
}

func doSplitToPaneRow(ctx context.Context, tc *tmux.Client, wdir, winT, fromPane string, st PaneStep) (newID string, row PlacedPane, _ error) {
	np, err := tc.SplitWindow(ctx, fromPane, st.TmuxSplit, wdir, st.RenderedCommand)
	if err != nil {
		return "", PlacedPane{}, err
	}
	pi, err2 := findPaneInWindow(ctx, tc, winT, np)
	if err2 != nil {
		return np, PlacedPane{TmuxWindowID: "?", TmuxPaneID: np, ToolID: st.ToolID, Command: st.RenderedCommand}, nil
	}
	return np, fromPaneInfo(pi, st), nil
}

func fromPaneInfo(p tmux.PaneInfo, st PaneStep) PlacedPane {
	return PlacedPane{
		TmuxWindowID: p.WindowIndex, TmuxPaneID: p.PaneID, ToolID: st.ToolID, Command: st.RenderedCommand,
	}
}

func findPaneInWindow(ctx context.Context, tc *tmux.Client, winT, wantPaneID string) (tmux.PaneInfo, error) {
	ps, e := tc.ListPanes(ctx, winT)
	if e != nil {
		return tmux.PaneInfo{}, e
	}
	for _, p := range ps {
		if p.PaneID == wantPaneID {
			return p, nil
		}
	}
	return tmux.PaneInfo{}, fmt.Errorf("pane %q not in window %q after layout step", wantPaneID, winT)
}

// firstPaneInWindow lists panes in the window and picks the lowest pane index.
func firstPaneInWindow(ctx context.Context, tc *tmux.Client, winT string, p0 PaneStep) (PlacedPane, error) {
	ps, err := tc.ListPanes(ctx, winT)
	if err != nil {
		return PlacedPane{}, err
	}
	if len(ps) < 1 {
		return PlacedPane{}, fmt.Errorf("list-panes on %q: no panes", winT)
	}
	sort.Slice(ps, func(i, j int) bool { return lessPaneIndex(ps[i].PaneIndex, ps[j].PaneIndex) })
	return fromPaneInfo(ps[0], p0), nil
}

func lessPaneIndex(a, b string) bool {
	ai, e1 := strconv.Atoi(a)
	bi, e2 := strconv.Atoi(b)
	if e1 == nil && e2 == nil {
		return ai < bi
	}
	return a < b
}

// RepairSamePlan rebuilds a layout by killing a session of the same name, if it exists, then re-running [ApplyPlan].
func RepairSamePlan(ctx context.Context, tc *tmux.Client, p *LaunchPlan) ([]PlacedPane, error) {
	if ok, e := tc.HasSession(ctx, p.TmuxSession); e != nil {
		return nil, e
	} else if ok {
		if e := tc.KillSession(ctx, p.TmuxSession); e != nil {
			return nil, e
		}
	}
	return ApplyPlan(ctx, tc, p)
}
