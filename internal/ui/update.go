package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/joshuagrant/cockpit/internal/app"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case loadResultMsg:
		m.loading = false
		m.data = msg.data
		m.err = msg.err
		m.clampCursors()
		if msg.err != nil {
			m.status = msg.err.Error()
		} else {
			m.status = "refreshed"
		}
		return m, nil
	case actionResultMsg:
		m.loading = false
		m.err = msg.err
		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}
		m.status = firstLine(msg.summary)
		if msg.refresh {
			m.loading = true
			return m, m.loadCmd()
		}
		return m, nil
	case inspectResultMsg:
		m.loading = false
		m.err = msg.err
		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}
		m.lastInspect = &msg.view
		m.status = "inspected " + msg.view.WorkspaceID + ": " + string(msg.view.Class)
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	default:
		return m, nil
	}
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.prompt != nil {
		return m.handlePromptKey(msg)
	}
	switch msg.String() {
	case "q", "ctrl+c":
		if m.help {
			m.help = false
			return m, nil
		}
		return m, tea.Quit
	case "?":
		m.help = !m.help
		return m, nil
	case "1":
		m.view = viewHome
	case "2":
		m.view = viewWorkspaces
	case "3":
		m.view = viewTemplates
	case "4":
		m.view = viewSessions
	case "tab", "l":
		m.view = nextView(m.view)
	case "shift+tab", "h":
		m.view = prevView(m.view)
	case "r":
		m.loading = true
		m.status = "refreshing"
		return m, m.loadCmd()
	case "j", "down":
		m.move(1)
	case "k", "up":
		m.move(-1)
	case "enter", "i":
		return m.inspectSelected()
	case "a":
		return m.resumeSelected()
	case "o":
		return m.openSelected()
	}
	return m, nil
}

func (m Model) handlePromptKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.prompt = nil
		m.status = "open template cancelled"
		return m, nil
	case "enter":
		p := *m.prompt
		m.prompt = nil
		targetType, targetID := parseTemplatePrompt(p.template, p.value)
		if targetID == "" {
			m.status = "template open needs a target id"
			return m, nil
		}
		m.loading = true
		return m, m.openTemplateCmd(p.template, targetType, targetID)
	case "backspace", "ctrl+h":
		if len(m.prompt.value) > 0 {
			m.prompt.value = m.prompt.value[:len(m.prompt.value)-1]
		}
	default:
		if msg.Type == tea.KeyRunes {
			m.prompt.value += msg.String()
		}
	}
	return m, nil
}

func parseTemplatePrompt(t app.TUITemplate, input string) (targetType, targetID string) {
	input = strings.TrimSpace(input)
	if len(t.TargetKinds) == 1 {
		return t.TargetKinds[0], input
	}
	a, b, ok := strings.Cut(input, "/")
	if ok {
		return strings.TrimSpace(a), strings.TrimSpace(b)
	}
	return "", input
}

func (m *Model) move(delta int) {
	switch m.view {
	case viewWorkspaces:
		m.workspaceCursor = clamp(m.workspaceCursor+delta, len(m.workspaces()))
	case viewTemplates:
		m.templateCursor = clamp(m.templateCursor+delta, len(m.templates()))
	case viewSessions:
		m.sessionCursor = clamp(m.sessionCursor+delta, len(m.sessionItems()))
	}
}

func (m Model) inspectSelected() (tea.Model, tea.Cmd) {
	switch m.view {
	case viewWorkspaces:
		w, ok := m.selectedWorkspace()
		if !ok {
			m.status = "no workspace selected"
			return m, nil
		}
		m.loading = true
		return m, m.inspectCmd(w.ID)
	case viewSessions:
		item, ok := m.selectedSessionItem()
		if !ok || item.workspaceID == "" {
			m.status = "no workspace selected for inspect"
			return m, nil
		}
		m.loading = true
		return m, m.inspectCmd(item.workspaceID)
	case viewTemplates:
		t, ok := m.selectedTemplate()
		if ok {
			m.status = "template " + t.Ref + " targets " + strings.Join(t.TargetKinds, ",")
		}
	}
	return m, nil
}

func (m Model) resumeSelected() (tea.Model, tea.Cmd) {
	w, ok := m.selectedWorkspace()
	if m.view == viewSessions {
		if item, itemOK := m.selectedSessionItem(); itemOK && item.workspaceID != "" {
			w.ID = item.workspaceID
			ok = true
		}
	}
	if !ok || w.ID == "" {
		m.status = "resume requires a selected workspace"
		return m, nil
	}
	m.loading = true
	return m, m.resumeCmd(w.ID)
}

func (m Model) openSelected() (tea.Model, tea.Cmd) {
	switch m.view {
	case viewWorkspaces:
		w, ok := m.selectedWorkspace()
		if !ok {
			m.status = "open requires a selected workspace"
			return m, nil
		}
		m.loading = true
		return m, m.openWorkspaceCmd(w.ID)
	case viewTemplates:
		t, ok := m.selectedTemplate()
		if !ok {
			m.status = "open requires a selected template"
			return m, nil
		}
		m.prompt = &promptState{template: t}
		if len(t.TargetKinds) == 1 {
			m.status = "target id for " + t.TargetKinds[0]
		} else {
			m.status = "target as type/id"
		}
	}
	return m, nil
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
