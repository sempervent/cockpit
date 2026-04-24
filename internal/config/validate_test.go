package config

import (
	"testing"

	"github.com/joshuagrant/cockpit/pkg/models"
)

func TestValidateDuplicateHost(t *testing.T) {
	b := models.Bundle{
		ConfigDir: "/tmp",
		Hosts: []models.Host{
			{ID: "a", SSH: "u@a"},
			{ID: "a", SSH: "u@b"},
		},
	}
	if err := Validate(b); err == nil {
		t.Fatal("expected duplicate error")
	}
}

func TestValidateTemplateUnknownTool(t *testing.T) {
	b := models.Bundle{
		Tools: []models.Tool{
			{ID: "shell", Command: "x"},
		},
		Templates: []models.WorkspaceTemplate{{
			ID: "t1",
			Windows: []models.WindowTemplate{{
				Name: "w",
				Panes: []models.PaneTemplate{
					{Tool: "nope", Command: ""},
				},
			}},
		}},
	}
	if err := Validate(b); err == nil {
		t.Fatal("expected unknown tool")
	}
}

func TestValidateOKMinimal(t *testing.T) {
	b := models.Bundle{
		Tools: []models.Tool{
			{ID: "shell", Command: "x"},
		},
		Templates: []models.WorkspaceTemplate{{
			ID: "t1",
			Windows: []models.WindowTemplate{{
				Name: "w",
				Panes:  []models.PaneTemplate{{Tool: "shell"}},
			}},
		}},
	}
	if err := Validate(b); err != nil {
		t.Fatalf("expected ok, got %v", err)
	}
}
