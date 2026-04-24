package workspaces

import (
	"testing"

	"github.com/joshuagrant/cockpit/internal/targets"
	"github.com/joshuagrant/cockpit/internal/tmux"
	"github.com/joshuagrant/cockpit/pkg/models"
)

func TestBuildPlanMinimal(t *testing.T) {
	b := &models.Bundle{
		Tools: []models.Tool{
			{ID: "shell", Command: "echo {{ .Target.ID }}", Kind: "s"},
		},
	}
	tmpl := &models.WorkspaceTemplate{
		ID: "p1", Label: "L", TargetTypes: []string{"host"},
		Windows: []models.WindowTemplate{{
			Name: "m",
			Panes: []models.PaneTemplate{
				{Tool: "shell"},
			},
		}},
	}
	d := &targets.Data{Shell: "/bin/sh", Target: targets.TargetTmpl{ID: "h1", Kind: "host"}}
	_, err := BuildPlan(b, "bf", tmpl, "w1", "bf-w1", "/tmp", targets.Host, "h1", "lab", d)
	if err != nil {
		t.Fatal(err)
	}
}

func TestMapSplit(t *testing.T) {
	_, s, e := mapSplitDirection("right", 1)
	if e != nil || s != tmux.SplitHorizontal {
		t.Fatalf("right: %v, %v", s, e)
	}
	_, s2, e2 := mapSplitDirection("bottom", 1)
	if e2 != nil || s2 != tmux.SplitVertical {
		t.Fatalf("bottom: %v", s2)
	}
	if _, _, e3 := mapSplitDirection("weird", 1); e3 == nil {
		t.Fatal("expected err")
	}
}
