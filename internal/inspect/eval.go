package inspect

import (
	"github.com/joshuagrant/cockpit/internal/state"
	"github.com/joshuagrant/cockpit/internal/tmux"
)

// BuildWorkspaceView classifies a workspace row. [live] may be nil if the session is missing.
func BuildWorkspaceView(
	ws state.Workspace,
	binds []state.PaneBinding,
	hasSession bool,
	live *tmux.LiveSession,
) WorkspaceView {
	v := WorkspaceView{
		WorkspaceID: ws.ID,
		TemplateID:  ws.TemplateID,
		Target:      ws.TargetType + " / " + ws.TargetID,
		TmuxSession: ws.TmuxSession,
		DBStatus:    ws.Status,
		HasTmux:   hasSession,
		PaneRowsDB:  len(binds),
		Rows:        make([]PaneView, 0, len(binds)),
	}
	if live != nil {
		v.PanesTmux = live.TotalPanes()
		v.LivePanes = live.PaneIDSet()
	} else {
		v.PanesTmux = 0
		v.LivePanes = make(map[string]struct{})
	}

	if !hasSession {
		v.Class = WsStale
		v.Notes = append(v.Notes, "tmux has no such session; SQLite is ahead of the server (stale) or the session was killed")
		for _, b := range binds {
			v.Rows = append(v.Rows, PaneView{
				BindingID: b.ID, ToolID: b.ToolID, Window: b.TmuxWindowID, PaneInDB: b.TmuxPaneID, Class: PnMissingTmux, StillInTmux: false,
			})
		}
		return v
	}

	// live session: compare sets
	bindSet := make(map[string]struct{}, len(binds))
	for _, b := range binds {
		if b.TmuxPaneID != "" {
			bindSet[b.TmuxPaneID] = struct{}{}
		}
	}
	liveSet := v.LivePanes
	same := len(binds) == len(liveSet) && len(binds) == live.TotalPanes()
	if same {
		same = setsEqual(bindSet, liveSet)
	}
	if !same {
		v.Class = WsDrifted
		if len(binds) != v.PanesTmux {
			v.Notes = append(v.Notes, "pane count differs: sqlite has bindings for different cardinality than live tmux")
		} else {
			v.Notes = append(v.Notes, "tmux pane_ids do not match stored bindings (layout was changed, or partial restart)")
		}
	} else {
		v.Class = WsHealthy
	}
	for _, b := range binds {
		_, ok := liveSet[b.TmuxPaneID]
		cl := PnHealthy
		if !ok {
			cl = PnMissingTmux
		}
		v.Rows = append(v.Rows, PaneView{BindingID: b.ID, ToolID: b.ToolID, Window: b.TmuxWindowID, PaneInDB: b.TmuxPaneID, Class: cl, StillInTmux: ok})
	}
	// unknown live panes (only when counts or sets differ)
	if v.Class == WsDrifted {
		if len(binds) < live.TotalPanes() {
			for k := range liveSet {
				if !inSet(k, bindSet) {
					v.Notes = append(v.Notes, "tmux pane id "+k+" is not in sqlite — unknown tmux pane")
					v.Rows = append(v.Rows, PaneView{Class: PnUnboundTmux, PaneInDB: k, StillInTmux: true})
				}
			}
		}
	}
	return v
}

func inSet(s string, m map[string]struct{}) bool {
	_, ok := m[s]
	return ok
}

func setsEqual(a, b map[string]struct{}) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if _, ok := b[k]; !ok {
			return false
		}
	}
	return true
}
