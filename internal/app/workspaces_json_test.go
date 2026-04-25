package app

import (
	"encoding/json"
	"testing"

	"github.com/joshuagrant/cockpit/internal/state"
)

func TestNewWorkspaceListJSON(t *testing.T) {
	j := NewWorkspaceListJSON([]state.Workspace{{ID: "a", Name: "n", TemplateID: "t", TargetType: "h", TargetID: "x", TmuxSession: "s", Status: "active", CreatedAt: "c", UpdatedAt: "u"}})
	b, err := json.Marshal(j)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	if m["count"].(float64) != 1 {
		t.Fatalf("%v", m)
	}
}
