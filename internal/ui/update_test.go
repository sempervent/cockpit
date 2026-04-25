package ui

import (
	"context"
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/joshuagrant/cockpit/internal/app"
	"github.com/joshuagrant/cockpit/internal/inspect"
	"github.com/joshuagrant/cockpit/internal/state"
)

type fakeBackend struct {
	data         *app.TUISnapshot
	openedWS     string
	resumedWS    string
	openedTplRef string
	openedType   string
	openedID     string
}

func (f *fakeBackend) LoadSnapshot(context.Context) (*app.TUISnapshot, error) {
	return f.data, nil
}

func (f *fakeBackend) InspectWorkspace(context.Context, string) (inspect.WorkspaceView, error) {
	return inspect.WorkspaceView{WorkspaceID: "ws1", Class: inspect.WsHealthy}, nil
}

func (f *fakeBackend) ResumeWorkspace(_ context.Context, id string) (string, error) {
	f.resumedWS = id
	return "resumed " + id, nil
}

func (f *fakeBackend) OpenWorkspace(_ context.Context, id string) (string, error) {
	f.openedWS = id
	return "opened " + id, nil
}

func (f *fakeBackend) OpenTemplate(_ context.Context, ref, targetType, targetID string) (string, error) {
	f.openedTplRef = ref
	f.openedType = targetType
	f.openedID = targetID
	return "opened template", nil
}

func TestNavigationAndSelection(t *testing.T) {
	m := NewModel(&fakeBackend{data: snapshotFixture()})
	updated, _ := m.Update(loadResultMsg{data: snapshotFixture()})
	model := updated.(Model)
	model, _ = mustModel(model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("2")}))
	if model.view != viewWorkspaces {
		t.Fatalf("view = %v, want workspaces", model.view)
	}
	model, _ = mustModel(model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")}))
	if model.workspaceCursor != 1 {
		t.Fatalf("workspace cursor = %d, want 1", model.workspaceCursor)
	}
	model, _ = mustModel(model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")}))
	if model.workspaceCursor != 0 {
		t.Fatalf("workspace cursor = %d, want 0", model.workspaceCursor)
	}
}

func TestOpenWorkspaceDispatchesBackend(t *testing.T) {
	fb := &fakeBackend{data: snapshotFixture()}
	model := NewModel(fb)
	model.data = snapshotFixture()
	model.view = viewWorkspaces
	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	model = updated.(Model)
	if !model.loading {
		t.Fatalf("loading = false, want true")
	}
	if cmd == nil {
		t.Fatalf("expected command")
	}
	msg := cmd()
	if _, ok := msg.(actionResultMsg); !ok {
		t.Fatalf("cmd msg = %T, want actionResultMsg", msg)
	}
	if fb.openedWS != "ws1" {
		t.Fatalf("opened workspace = %q, want ws1", fb.openedWS)
	}
}

func TestTemplatePickerSingleKindSelection(t *testing.T) {
	fb := &fakeBackend{data: snapshotFixture()}
	model := NewModel(fb)
	model.data = snapshotFixture()
	model.view = viewTemplates
	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	model = updated.(Model)
	if cmd != nil {
		t.Fatalf("open picker returned unexpected command")
	}
	if model.picker == nil || model.picker.stage != pickerTarget || model.picker.selectedKind != "host" {
		t.Fatalf("picker = %#v, want host target stage", model.picker)
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	model = updated.(Model)
	if model.picker.targetCursor != 1 {
		t.Fatalf("target cursor = %d, want 1", model.picker.targetCursor)
	}
	_, cmd = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatalf("expected template open command")
	}
	_ = cmd()
	if fb.openedTplRef != "tpl1" || fb.openedType != "host" || fb.openedID != "pi-k3s-0" {
		t.Fatalf("open template = %q %q %q", fb.openedTplRef, fb.openedType, fb.openedID)
	}
}

func TestTemplatePickerMultiKindThenTarget(t *testing.T) {
	fb := &fakeBackend{data: snapshotFixture()}
	model := NewModel(fb)
	model.data = snapshotFixture()
	model.view = viewTemplates
	model.templateCursor = 1
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	model = updated.(Model)
	if model.picker == nil || model.picker.stage != pickerKind {
		t.Fatalf("picker = %#v, want kind stage", model.picker)
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	model = updated.(Model)
	if model.picker.kindCursor != 1 {
		t.Fatalf("kind cursor = %d, want 1", model.picker.kindCursor)
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if model.picker.stage != pickerTarget || model.picker.selectedKind != "project" {
		t.Fatalf("picker = %#v, want project target stage", model.picker)
	}
	_, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatalf("expected open command")
	}
	_ = cmd()
	if fb.openedType != "project" || fb.openedID != "onnx-grafana" {
		t.Fatalf("open target = %q/%q", fb.openedType, fb.openedID)
	}
}

func TestTemplatePickerManualFallbackAndCancel(t *testing.T) {
	fb := &fakeBackend{data: snapshotFixture()}
	model := NewModel(fb)
	model.data = snapshotFixture()
	model.view = viewTemplates
	model.templateCursor = 2
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	model = updated.(Model)
	if model.picker == nil || model.picker.stage != pickerManual || model.picker.selectedKind != "cluster" {
		t.Fatalf("picker = %#v, want manual cluster stage", model.picker)
	}
	for _, r := range "adhoc" {
		updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		model = updated.(Model)
	}
	if model.picker.manual != "adhoc" {
		t.Fatalf("manual = %q", model.picker.manual)
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model = updated.(Model)
	if model.picker != nil {
		t.Fatalf("picker still open after cancel")
	}
	if fb.openedTplRef != "" {
		t.Fatalf("unexpected open: %q", fb.openedTplRef)
	}
}

func TestTemplatePickerBackFromTargetToKind(t *testing.T) {
	model := NewModel(&fakeBackend{data: snapshotFixture()})
	model.data = snapshotFixture()
	model.view = viewTemplates
	model.templateCursor = 1
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if model.picker.stage != pickerTarget {
		t.Fatalf("stage = %v, want target", model.picker.stage)
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")})
	model = updated.(Model)
	if model.picker == nil || model.picker.stage != pickerKind {
		t.Fatalf("picker = %#v, want kind stage", model.picker)
	}
}

func TestLoadErrorIsRenderedAsStatus(t *testing.T) {
	want := errors.New("state db unavailable")
	model := NewModel(&fakeBackend{})
	updated, _ := model.Update(loadResultMsg{err: want})
	got := updated.(Model)
	if got.status != want.Error() || got.err != want {
		t.Fatalf("status=%q err=%v", got.status, got.err)
	}
}

func mustModel(m tea.Model, cmd tea.Cmd) (Model, tea.Cmd) {
	return m.(Model), cmd
}

func snapshotFixture() *app.TUISnapshot {
	return &app.TUISnapshot{
		Workspaces: []state.Workspace{
			{ID: "ws1", Name: "Host Debug", TemplateID: "tpl1", TargetType: "host", TargetID: "pi", TmuxSession: "blackframe-ws1", Status: state.StatusActive},
			{ID: "ws2", Name: "Cluster", TemplateID: "tpl2", TargetType: "cluster", TargetID: "home", TmuxSession: "blackframe-ws2", Status: state.StatusStale},
		},
		Templates: []app.TUITemplate{
			{Ref: "tpl1", LogicalID: "tpl1", Name: "Host Debug", Source: "bundle", TargetKinds: []string{"host"}, Windows: 1, Panes: 2},
			{Ref: "tpl-multi", LogicalID: "tpl-multi", Name: "Multi", Source: "bundle", TargetKinds: []string{"host", "project"}, Windows: 1, Panes: 1},
			{Ref: "tpl-cluster", LogicalID: "tpl-cluster", Name: "Cluster", Source: "bundle", TargetKinds: []string{"cluster"}, Windows: 1, Panes: 1},
		},
		Targets: map[string][]app.TUITargetOption{
			"host": {
				{Kind: "host", ID: "gateway", Label: "gateway", Detail: "root@gateway"},
				{Kind: "host", ID: "pi-k3s-0", Label: "pi-k3s-0", Detail: "sempervent@pi-k3s-0"},
			},
			"project": {
				{Kind: "project", ID: "onnx-grafana", Label: "ONNX Grafana Plugin", Detail: "/apps/onnx-grafana"},
			},
			"cluster": nil,
		},
		Sessions: &inspect.SessionsReport{
			SessionPrefix: "blackframe",
			Workspaces: []inspect.WorkspaceView{
				{WorkspaceID: "ws1", Class: inspect.WsHealthy, TemplateID: "tpl1", Target: "host/pi", TmuxSession: "blackframe-ws1"},
			},
		},
	}
}
