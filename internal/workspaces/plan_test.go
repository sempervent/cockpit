package workspaces

import (
	"strings"
	"testing"

	"github.com/joshuagrant/cockpit/internal/targets"
	"github.com/joshuagrant/cockpit/internal/templates"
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

func TestBuildPlanFromIR_PaneEnvTemplateRender(t *testing.T) {
	ir := &templates.IR{
		SchemaVersion: templates.SchemaVersion,
		ID: "env-t", Label: "env", TargetKinds: []string{"cluster"},
		Windows: []templates.WindowIR{{
			Name: "w",
			Panes: []templates.PaneIR{{
				Tool: "shell", Command: "true",
				Env: map[string]string{
					"BF__KUBECONTEXT": "{{ .Target.KubeContext }}",
					"BF__SKIP":        "{{ .Cluster.Notes }}",
				},
			}},
		}},
	}
	if err := templates.NormalizeIR(ir); err != nil {
		t.Fatal(err)
	}
	if err := templates.ValidateTemplateIR(ir); err != nil {
		t.Fatal(err)
	}
	b := &models.Bundle{Tools: []models.Tool{{ID: "shell", Command: "exec $SHELL"}}}
	d := targets.NewData(targets.Ref{
		Kind: targets.Cluster, ID: "homelab", Label: "homelab",
		Cluster: &models.Cluster{ID: "homelab", Label: "homelab", KubeContext: "ctx-h", Notes: ""},
	}, "/bin/sh")
	pl, err := BuildPlanFromIR(b, "bf", ir, "w", "sess", "/tmp", targets.Cluster, "homelab", "homelab", d)
	if err != nil {
		t.Fatal(err)
	}
	cmd := pl.WindowOrders[0].Panes[0].RenderedCommand
	if want := "export BF__KUBECONTEXT=\"ctx-h\""; !strings.Contains(cmd, want) {
		t.Fatalf("command missing kube export: %q", cmd)
	}
	if strings.Contains(cmd, "BF__SKIP") {
		t.Fatalf("empty-template env key should be omitted, got: %q", cmd)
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
