package ui

import (
	"github.com/joshuagrant/cockpit/internal/app"
	"github.com/joshuagrant/cockpit/internal/inspect"
	"github.com/joshuagrant/cockpit/internal/state"
)

func (m Model) workspaces() []state.Workspace {
	if m.data == nil {
		return nil
	}
	return m.data.Workspaces
}

func (m Model) templates() []app.TUITemplate {
	if m.data == nil {
		return nil
	}
	return m.data.Templates
}

func (m Model) targets(kind string) []app.TUITargetOption {
	if m.data == nil || m.data.Targets == nil {
		return nil
	}
	return m.data.Targets[kind]
}

func (m Model) sessions() *inspect.SessionsReport {
	if m.data == nil {
		return nil
	}
	return m.data.Sessions
}

func (m Model) selectedWorkspace() (state.Workspace, bool) {
	rows := m.workspaces()
	if len(rows) == 0 || m.workspaceCursor < 0 || m.workspaceCursor >= len(rows) {
		return state.Workspace{}, false
	}
	return rows[m.workspaceCursor], true
}

func (m Model) selectedTemplate() (app.TUITemplate, bool) {
	rows := m.templates()
	if len(rows) == 0 || m.templateCursor < 0 || m.templateCursor >= len(rows) {
		return app.TUITemplate{}, false
	}
	return rows[m.templateCursor], true
}

type sessionItem struct {
	label       string
	workspaceID string
	class       string
}

func (m Model) sessionItems() []sessionItem {
	rep := m.sessions()
	if rep == nil {
		return nil
	}
	out := make([]sessionItem, 0, len(rep.Workspaces)+len(rep.OrphansTmux))
	for _, w := range rep.Workspaces {
		out = append(out, sessionItem{
			label:       w.WorkspaceID + "  " + string(w.Class) + "  " + w.TmuxSession,
			workspaceID: w.WorkspaceID,
			class:       string(w.Class),
		})
	}
	for _, o := range rep.OrphansTmux {
		out = append(out, sessionItem{label: o.SessionName + "  orphaned-tmux", class: string(o.Class)})
	}
	return out
}

func (m Model) selectedSessionItem() (sessionItem, bool) {
	rows := m.sessionItems()
	if len(rows) == 0 || m.sessionCursor < 0 || m.sessionCursor >= len(rows) {
		return sessionItem{}, false
	}
	return rows[m.sessionCursor], true
}

func (m *Model) clampCursors() {
	m.workspaceCursor = clamp(m.workspaceCursor, len(m.workspaces()))
	m.templateCursor = clamp(m.templateCursor, len(m.templates()))
	m.sessionCursor = clamp(m.sessionCursor, len(m.sessionItems()))
}

func clamp(n, length int) int {
	if length <= 0 {
		return 0
	}
	if n < 0 {
		return 0
	}
	if n >= length {
		return length - 1
	}
	return n
}
