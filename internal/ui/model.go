package ui

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/joshuagrant/cockpit/internal/app"
	"github.com/joshuagrant/cockpit/internal/inspect"
)

// Model is the Bubble Tea state for the operator cockpit.
type Model struct {
	backend Backend
	data    *app.TUISnapshot

	view    viewID
	loading bool
	status  string
	err     error
	help    bool
	picker  *targetPickerState

	width  int
	height int

	workspaceCursor int
	templateCursor  int
	sessionCursor   int
	lastInspect     *inspect.WorkspaceView
}

// NewModel creates a cockpit model backed by the app service.
func NewModel(backend Backend) Model {
	return Model{backend: backend, view: viewHome, status: "loading cockpit data"}
}

// NewApp returns a configured Bubble Tea program.
func NewApp(configDir string) *tea.Program {
	return tea.NewProgram(NewModel(app.NewTUIService(configDir)), tea.WithAltScreen())
}

func (m Model) Init() tea.Cmd {
	return m.loadCmd()
}

func (m Model) loadCmd() tea.Cmd {
	return func() tea.Msg {
		if m.backend == nil {
			return loadResultMsg{err: errNoBackend{}}
		}
		data, err := m.backend.LoadSnapshot(context.Background())
		return loadResultMsg{data: data, err: err}
	}
}

func (m Model) inspectCmd(id string) tea.Cmd {
	return func() tea.Msg {
		v, err := m.backend.InspectWorkspace(context.Background(), id)
		return inspectResultMsg{view: v, err: err}
	}
}

func (m Model) resumeCmd(id string) tea.Cmd {
	return func() tea.Msg {
		s, err := m.backend.ResumeWorkspace(context.Background(), id)
		return actionResultMsg{summary: s, err: err, refresh: true}
	}
}

func (m Model) openWorkspaceCmd(id string) tea.Cmd {
	return func() tea.Msg {
		s, err := m.backend.OpenWorkspace(context.Background(), id)
		return actionResultMsg{summary: s, err: err, refresh: true}
	}
}

func (m Model) openTemplateCmd(t app.TUITemplate, targetType, targetID string) tea.Cmd {
	return func() tea.Msg {
		s, err := m.backend.OpenTemplate(context.Background(), t.Ref, targetType, targetID)
		return actionResultMsg{summary: s, err: err, refresh: true}
	}
}

type errNoBackend struct{}

func (errNoBackend) Error() string { return "ui: no backend configured" }
