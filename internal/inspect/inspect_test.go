package inspect

import (
	"testing"

	"github.com/joshuagrant/cockpit/internal/state"
	"github.com/joshuagrant/cockpit/internal/tmux"
)

func TestBuildWorkspaceView_healthy(t *testing.T) {
	ws := state.Workspace{ID: "x", TmuxSession: "s", Status: state.StatusActive, TargetType: "h", TargetID: "1", TemplateID: "t1"}
	binds := []state.PaneBinding{
		{ID: 1, TmuxPaneID: "%0", TmuxWindowID: "0"},
	}
	live := tmux.LiveSession{
		SessionName: "s",
		Windows: []tmux.LiveWindow{{
			WindowIndex: "0",
			Panes:       []tmux.PaneInfo{{PaneID: "%0", WindowIndex: "0"}},
		}},
	}
	v := BuildWorkspaceView(ws, binds, true, &live)
	if v.Class != WsHealthy {
		t.Fatalf("want healthy got %s", v.Class)
	}
}

func TestBuildWorkspaceView_stale(t *testing.T) {
	ws := state.Workspace{ID: "x", TmuxSession: "s-missing", Status: "active", TargetType: "h", TargetID: "1", TemplateID: "t1"}
	binds := []state.PaneBinding{{ID: 1, TmuxPaneID: "%0"}}
	v := BuildWorkspaceView(ws, binds, false, nil)
	if v.Class != WsStale {
		t.Fatalf("want stale got %s", v.Class)
	}
}

func TestBuildWorkspaceView_driftedCount(t *testing.T) {
	ws := state.Workspace{ID: "x", TmuxSession: "s", Status: "active", TargetType: "h", TargetID: "1", TemplateID: "t1"}
	b := []state.PaneBinding{{ID: 1, TmuxPaneID: "%0"}}
	live := tmux.LiveSession{Windows: []tmux.LiveWindow{{WindowIndex: "0", Panes: []tmux.PaneInfo{
		{PaneID: "%0"}, {PaneID: "%1"},
	}}}}
	v := BuildWorkspaceView(ws, b, true, &live)
	if v.Class != WsDrifted {
		t.Fatalf("want drifted got %s", v.Class)
	}
}

func TestBuildWorkspaceView_driftedSet(t *testing.T) {
	ws := state.Workspace{ID: "x", TmuxSession: "s", Status: "active", TargetType: "h", TargetID: "1", TemplateID: "t1"}
	b := []state.PaneBinding{{ID: 1, TmuxPaneID: "%0"}}
	live := tmux.LiveSession{Windows: []tmux.LiveWindow{{WindowIndex: "0", Panes: []tmux.PaneInfo{
		{PaneID: "%1"},
	}}}}
	v := BuildWorkspaceView(ws, b, true, &live)
	if v.Class != WsDrifted {
		t.Fatalf("want drifted got %s", v.Class)
	}
}

