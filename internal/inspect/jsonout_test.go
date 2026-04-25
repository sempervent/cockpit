package inspect

import (
	"encoding/json"
	"testing"

	"github.com/joshuagrant/cockpit/internal/state"
)

func TestNewSessionsInspectionJSON_roundTrip(t *testing.T) {
	rep := &SessionsReport{
		SessionPrefix: "bf",
		Workspaces: []WorkspaceView{
			{WorkspaceID: "a", Class: WsHealthy, TemplateID: "t", TmuxSession: "bf-a", DBStatus: "active", HasTmux: true, PanesTmux: 1, PaneRowsDB: 1},
		},
		OrphansTmux: []TmuxOrphan{{SessionName: "x", Class: WsOrphanTmux}},
	}
	j := NewSessionsInspectionJSON(rep)
	b, err := json.Marshal(j)
	if err != nil {
		t.Fatal(err)
	}
	var out SessionsInspectionJSON
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if out.Command != "inspect sessions" || out.Summary.WorkspaceRows != 1 {
		t.Fatalf("decode: %#v", out)
	}
}

func TestNewWorkspaceInspectJSON_includesState(t *testing.T) {
	ws := state.Workspace{ID: "w1", Name: "n", TemplateID: "tmpl", TargetType: "h", TargetID: "1", TmuxSession: "s", Status: "active", CreatedAt: "t0", UpdatedAt: "t1"}
	v := WorkspaceView{WorkspaceID: "w1", Class: WsStale, TmuxSession: "s", HasTmux: false}
	x := NewWorkspaceInspectJSON(ws, nil, v, nil)
	if x.Workspace == nil || x.Workspace.ID != "w1" {
		t.Fatalf("workspace: %#v", x.Workspace)
	}
	_, err := json.Marshal(x)
	if err != nil {
		t.Fatal(err)
	}
}
