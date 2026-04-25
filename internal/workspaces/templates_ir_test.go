package workspaces

import (
	"path/filepath"
	"testing"

	"github.com/joshuagrant/cockpit/internal/targets"
	"github.com/joshuagrant/cockpit/internal/templates"
	"github.com/joshuagrant/cockpit/pkg/models"
)

func TestBuildPlanFromIR_EquivalentIngestFormats(t *testing.T) {
	dir := filepath.Join("..", "..", "configs", "examples", "template-ingest")
	pYAML := filepath.Join(dir, "host-debug-equiv.yaml")
	pHCL := filepath.Join(dir, "host-debug-equiv.hcl")
	irYAML, _, err := templates.DecodeFile(pYAML, "")
	if err != nil {
		t.Fatal(err)
	}
	irHCL, _, err := templates.DecodeFile(pHCL, "")
	if err != nil {
		t.Fatal(err)
	}
	b := &models.Bundle{
		Tools: []models.Tool{
			{ID: "ssh", Command: `ssh {{ .Target.SSH }}`},
			{ID: "btop", Command: "btop"},
		},
	}
	d := targets.NewData(targets.Ref{
		Kind: targets.Host, ID: "gw", Label: "gw",
		Host: &models.Host{ID: "gw", Label: "gw", SSH: "gw.example"},
	}, "/bin/bash")
	pl1, err := BuildPlanFromIR(b, "bf", irYAML, "w1", "bf-w1", "/tmp", targets.Host, "gw", "gw", d)
	if err != nil {
		t.Fatal(err)
	}
	pl2, err := BuildPlanFromIR(b, "bf", irHCL, "w1", "bf-w1", "/tmp", targets.Host, "gw", "gw", d)
	if err != nil {
		t.Fatal(err)
	}
	if len(pl1.WindowOrders) != len(pl2.WindowOrders) {
		t.Fatalf("windows %d vs %d", len(pl1.WindowOrders), len(pl2.WindowOrders))
	}
	if len(pl1.WindowOrders[0].Panes) != len(pl2.WindowOrders[0].Panes) {
		t.Fatalf("panes %d vs %d", len(pl1.WindowOrders[0].Panes), len(pl2.WindowOrders[0].Panes))
	}
	for i := range pl1.WindowOrders[0].Panes {
		if pl1.WindowOrders[0].Panes[i].RenderedCommand != pl2.WindowOrders[0].Panes[i].RenderedCommand {
			t.Fatalf("pane %d cmd differ:\n%q\n%q", i, pl1.WindowOrders[0].Panes[i].RenderedCommand, pl2.WindowOrders[0].Panes[i].RenderedCommand)
		}
	}
}
