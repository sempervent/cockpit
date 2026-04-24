package tmux

import (
	"context"
	"fmt"
	"sort"
	"strconv"
)

// LiveWindow is one window in a live tmux session with all its panes.
type LiveWindow struct {
	WindowID    string
	WindowIndex string
	WindowName  string
	Panes       []PaneInfo
}

// LiveSession is a snapshot of windows and panes for a session (for inspection / drift).
// Built only via [Client.ListLiveSession] — no tmux subcommands outside this package.
type LiveSession struct {
	SessionName string
	Windows     []LiveWindow
}

// TotalPanes returns the count of all panes across windows.
func (l LiveSession) TotalPanes() int {
	n := 0
	for _, w := range l.Windows {
		n += len(w.Panes)
	}
	return n
}

// PaneIDSet is all #{pane_id} values in the session.
func (l LiveSession) PaneIDSet() map[string]struct{} {
	m := make(map[string]struct{})
	for _, w := range l.Windows {
		for _, p := range w.Panes {
			if p.PaneID != "" {
				m[p.PaneID] = struct{}{}
			}
		}
	}
	return m
}

// ListLiveSession lists all windows, then for each window lists all panes in that window.
func (c *Client) ListLiveSession(ctx context.Context, sessionName string) (LiveSession, error) {
	if sessionName == "" {
		return LiveSession{}, fmt.Errorf("tmux ListLiveSession: empty session")
	}
	if err := c.requireAvailable(); err != nil {
		return LiveSession{}, err
	}
	wins, err := c.ListWindows(ctx, sessionName)
	if err != nil {
		return LiveSession{}, err
	}
	out := LiveSession{SessionName: sessionName}
	for _, w := range wins {
		tgt := sessionName + ":" + w.Index
		panes, err2 := c.ListPanes(ctx, tgt)
		if err2 != nil {
			return LiveSession{}, err2
		}
		out.Windows = append(out.Windows, LiveWindow{
			WindowID:    w.ID,
			WindowIndex: w.Index,
			WindowName:  w.Name,
			Panes:       panes,
		})
	}
	return out, nil
}

// FlatPanesInSessionOrder returns panes ordered by (window index asc, pane index asc).
func (l LiveSession) FlatPanesInSessionOrder() []PaneInfo {
	if len(l.Windows) == 0 {
		return nil
	}
	ww := append([]LiveWindow(nil), l.Windows...)
	sort.Slice(ww, func(i, j int) bool { return windowIndexLess(ww[i].WindowIndex, ww[j].WindowIndex) })
	var flat []PaneInfo
	for _, w := range ww {
		panes := append([]PaneInfo(nil), w.Panes...)
		sort.Slice(panes, func(i, j int) bool { return paneIndexLess(panes[i].PaneIndex, panes[j].PaneIndex) })
		flat = append(flat, panes...)
	}
	return flat
}

func windowIndexLess(a, b string) bool {
	ai, e1 := strconv.Atoi(a)
	bi, e2 := strconv.Atoi(b)
	if e1 == nil && e2 == nil {
		return ai < bi
	}
	return a < b
}

func paneIndexLess(a, b string) bool {
	ai, e1 := strconv.Atoi(a)
	bi, e2 := strconv.Atoi(b)
	if e1 == nil && e2 == nil {
		return ai < bi
	}
	return a < b
}

// IsBlackframeManagedSession returns true if the session name is owned by the app: exact prefix
// sessionPrefix + "-" (e.g. "blackframe", "blackframe-foo" not "blackframe" alone if prefix is blackframe...).
// A session "blackframe" with prefix "blackframe" is treated as NOT managed (no workspace id part).
func IsBlackframeManagedSession(sessionName, sessionPrefix string) bool {
	if sessionName == "" || sessionPrefix == "" {
		return false
	}
	if sessionName == sessionPrefix {
		return false
	}
	need := sessionPrefix + "-"
	return len(sessionName) > len(need) && sessionName[:len(need)] == need
}
