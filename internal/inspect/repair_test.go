package inspect

import (
	"testing"

	"github.com/joshuagrant/cockpit/internal/tmux"
	"github.com/joshuagrant/cockpit/internal/workspaces"
)

func TestLiveMatchesPlan_mismatch(t *testing.T) {
	plan := &workspaces.LaunchPlan{
		WindowOrders: []workspaces.WindowPlan{
			{Panes: make([]workspaces.PaneStep, 2)},
			{Panes: make([]workspaces.PaneStep, 1)},
		},
	}
	live := &tmux.LiveSession{Windows: []tmux.LiveWindow{
		{WindowIndex: "0", Panes: make([]tmux.PaneInfo, 2)},
		{WindowIndex: "1", Panes: make([]tmux.PaneInfo, 2)}, // 2 not 1
	}}
	if err := liveMatchesPlan(live, plan); err == nil {
		t.Fatal("expected mismatch")
	}
}

func TestLiveMatchesPlan_ok(t *testing.T) {
	plan := &workspaces.LaunchPlan{
		WindowOrders: []workspaces.WindowPlan{
			{Panes: make([]workspaces.PaneStep, 2)},
			{Panes: make([]workspaces.PaneStep, 1)},
		},
	}
	live := &tmux.LiveSession{Windows: []tmux.LiveWindow{
		{WindowIndex: "0", Panes: make([]tmux.PaneInfo, 2)},
		{WindowIndex: "1", Panes: make([]tmux.PaneInfo, 1)},
	}}
	if err := liveMatchesPlan(live, plan); err != nil {
		t.Fatal(err)
	}
}
