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
	if m.picker != nil {
		return m.handlePickerKey(msg)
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

func (m Model) handlePickerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	p := m.picker
	switch msg.String() {
	case "esc", "q":
		m.picker = nil
		m.status = "open template cancelled"
		return m, nil
	case "b", "left":
		return m.backPicker()
	case "m":
		if p.stage != pickerManual {
			if p.selectedKind == "" && len(p.kinds) == 1 {
				p.selectedKind = p.kinds[0]
			}
			if p.selectedKind == "" {
				m.status = "choose a target kind before manual entry"
				return m, nil
			}
			p.stage = pickerManual
			p.manual = ""
			m.status = "manual target id for " + p.selectedKind
		} else {
			p.manual += "m"
		}
	case "enter":
		switch p.stage {
		case pickerKind:
			if len(p.kinds) == 0 {
				m.status = "template has no target kinds"
				return m, nil
			}
			p.selectedKind = p.kinds[p.kindCursor]
			p.targetCursor = 0
			if len(m.targets(p.selectedKind)) == 0 {
				p.stage = pickerManual
				p.manual = ""
				m.status = "no known " + p.selectedKind + " targets; enter target id"
			} else {
				p.stage = pickerTarget
				m.status = "choose " + p.selectedKind + " target"
			}
			return m, nil
		case pickerTarget:
			targets := m.targets(p.selectedKind)
			if len(targets) == 0 {
				p.stage = pickerManual
				p.manual = ""
				m.status = "no known " + p.selectedKind + " targets; enter target id"
				return m, nil
			}
			tgt := targets[p.targetCursor]
			m.picker = nil
			m.loading = true
			return m, m.openTemplateCmd(p.template, p.selectedKind, tgt.ID)
		case pickerManual:
			targetID := strings.TrimSpace(p.manual)
			if targetID == "" {
				m.status = "template open needs a target id"
				return m, nil
			}
			m.picker = nil
			m.loading = true
			return m, m.openTemplateCmd(p.template, p.selectedKind, targetID)
		}
	case "backspace", "ctrl+h":
		if p.stage == pickerManual && len(p.manual) > 0 {
			p.manual = p.manual[:len(p.manual)-1]
		}
	case "j", "down":
		m.movePicker(1)
	case "k", "up":
		m.movePicker(-1)
	default:
		if p.stage == pickerManual && msg.Type == tea.KeyRunes {
			p.manual += msg.String()
		}
	}
	return m, nil
}

func (m Model) backPicker() (tea.Model, tea.Cmd) {
	p := m.picker
	if p == nil {
		return m, nil
	}
	switch p.stage {
	case pickerKind:
		m.picker = nil
		m.status = "open template cancelled"
	case pickerTarget:
		if len(p.kinds) > 1 {
			p.stage = pickerKind
			m.status = "choose target kind"
		} else {
			m.picker = nil
			m.status = "open template cancelled"
		}
	case pickerManual:
		if len(m.targets(p.selectedKind)) > 0 {
			p.stage = pickerTarget
			m.status = "choose " + p.selectedKind + " target"
		} else if len(p.kinds) > 1 {
			p.stage = pickerKind
			m.status = "choose target kind"
		} else {
			m.picker = nil
			m.status = "open template cancelled"
		}
	}
	return m, nil
}

func (m *Model) movePicker(delta int) {
	p := m.picker
	if p == nil {
		return
	}
	switch p.stage {
	case pickerKind:
		p.kindCursor = clamp(p.kindCursor+delta, len(p.kinds))
	case pickerTarget:
		p.targetCursor = clamp(p.targetCursor+delta, len(m.targets(p.selectedKind)))
	}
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
		p := newTargetPicker(t, m)
		m.picker = &p
		if p.stage == pickerKind {
			m.status = "choose target kind"
		} else if p.selectedKind == "" {
			m.status = "template has no target kinds"
		} else if p.stage == pickerManual {
			m.status = "no known " + p.selectedKind + " targets; enter target id"
		} else {
			m.status = "choose " + p.selectedKind + " target"
		}
	}
	return m, nil
}

func newTargetPicker(t app.TUITemplate, m Model) targetPickerState {
	kinds := normalizedKinds(t.TargetKinds)
	p := targetPickerState{template: t, kinds: kinds}
	switch len(kinds) {
	case 0:
		p.stage = pickerManual
	case 1:
		p.selectedKind = kinds[0]
		if len(m.targets(p.selectedKind)) == 0 {
			p.stage = pickerManual
		} else {
			p.stage = pickerTarget
		}
	default:
		p.stage = pickerKind
	}
	return p
}

func normalizedKinds(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, k := range in {
		k = strings.TrimSpace(strings.ToLower(k))
		if k == "" {
			continue
		}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, k)
	}
	return out
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
