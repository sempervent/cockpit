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

func TestTemplatePromptParsesSingleTargetKind(t *testing.T) {
	fb := &fakeBackend{data: snapshotFixture()}
	model := NewModel(fb)
	model.data = snapshotFixture()
	model.view = viewTemplates
	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	model = updated.(Model)
	if cmd != nil {
		t.Fatalf("open prompt returned unexpected command")
	}
	for _, r := range "pi-k3s-0" {
		updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		model = updated.(Model)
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
		},
		Sessions: &inspect.SessionsReport{
			SessionPrefix: "blackframe",
			Workspaces: []inspect.WorkspaceView{
				{WorkspaceID: "ws1", Class: inspect.WsHealthy, TemplateID: "tpl1", Target: "host/pi", TmuxSession: "blackframe-ws1"},
			},
		},
	}
}
