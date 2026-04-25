package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/joshuagrant/cockpit/internal/app"
	"github.com/joshuagrant/cockpit/internal/inspect"
	"github.com/joshuagrant/cockpit/internal/state"
)

func (m Model) View() string {
	if m.help {
		return m.frame(m.helpView())
	}
	if m.picker != nil {
		return m.frame(m.mainView() + "\n\n" + m.targetPickerView())
	}
	return m.frame(m.mainView())
}

func (m Model) frame(body string) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("blackframe"))
	b.WriteString(" ")
	b.WriteString(m.tabs())
	b.WriteString("\n")
	if m.loading {
		b.WriteString(mutedStyle.Render("loading..."))
		b.WriteString("\n")
	}
	if m.err != nil {
		b.WriteString(errorStyle.Render(m.err.Error()))
		b.WriteString("\n")
	}
	b.WriteString(body)
	b.WriteString("\n")
	b.WriteString(m.statusBar())
	return b.String()
}

func (m Model) tabs() string {
	tabs := []viewID{viewHome, viewWorkspaces, viewTemplates, viewSessions}
	parts := make([]string, 0, len(tabs))
	for i, v := range tabs {
		label := fmt.Sprintf("%d %s", i+1, v.String())
		if m.view == v {
			parts = append(parts, activeTab.Render(label))
		} else {
			parts = append(parts, tabStyle.Render(label))
		}
	}
	return strings.Join(parts, " ")
}

func (m Model) mainView() string {
	switch m.view {
	case viewHome:
		return m.homeView()
	case viewWorkspaces:
		return m.workspacesView()
	case viewTemplates:
		return m.templatesView()
	case viewSessions:
		return m.sessionsView()
	default:
		return ""
	}
}

func (m Model) homeView() string {
	if m.data == nil {
		return mutedStyle.Render("No data loaded yet.")
	}
	var b strings.Builder
	d := m.data.Doctor
	if d != nil {
		state := okStyle.Render("ok")
		if d.Degraded {
			state = warnStyle.Render("degraded")
		}
		fmt.Fprintf(&b, "System: %s  config=%s  tmux=%s\n", state, boolWord(d.Config.OK), boolWord(d.Tmux.Available))
		if d.Consistency != nil {
			fmt.Fprintf(&b, "Consistency: workspaces=%d healthy=%d stale=%d drifted=%d orphan=%d\n",
				d.Consistency.Workspaces, d.Consistency.Healthy, d.Consistency.Stale, d.Consistency.Drifted, d.Consistency.OrphanTmux)
		}
	}
	fmt.Fprintf(&b, "\nPersisted workspaces: %d\n", len(m.workspaces()))
	for i, w := range takeWorkspaces(m.workspaces(), 5) {
		fmt.Fprintf(&b, "  %d. %s  %s  %s/%s\n", i+1, w.ID, w.Status, w.TargetType, w.TargetID)
	}
	fmt.Fprintf(&b, "\nTemplates: %d imported/bundle\n", len(m.templates()))
	for i, t := range takeTemplates(m.templates(), 5) {
		fmt.Fprintf(&b, "  %d. %s  %s  targets=%s\n", i+1, templateName(t), t.Source, strings.Join(t.TargetKinds, ","))
	}
	if m.sessions() != nil {
		c := sessionCounts(m.sessions())
		fmt.Fprintf(&b, "\nSessions: healthy=%d stale=%d drifted=%d orphan=%d\n", c.healthy, c.stale, c.drifted, c.orphan)
	}
	b.WriteString("\n" + mutedStyle.Render(keyHints))
	return b.String()
}

func (m Model) workspacesView() string {
	rows := m.workspaces()
	if len(rows) == 0 {
		return mutedStyle.Render("No persisted workspaces. Open a template from the Templates tab or use the CLI.")
	}
	list := make([]string, 0, len(rows))
	for i, w := range rows {
		cursor := "  "
		if i == m.workspaceCursor {
			cursor = "> "
		}
		list = append(list, fmt.Sprintf("%s%-28s %-8s %-16s %-16s %s", cursor, trunc(w.ID, 28), w.Status, trunc(w.TemplateID, 16), trunc(w.TargetType+"/"+w.TargetID, 16), trunc(w.TmuxSession, 28)))
	}
	detail := "Select a workspace."
	if w, ok := m.selectedWorkspace(); ok {
		detail = workspaceDetail(w, m.lastInspect)
	}
	return twoPane("WORKSPACE                         STATUS   TEMPLATE         TARGET           TMUX", strings.Join(list, "\n"), "DETAIL", detail, m.width)
}

func (m Model) templatesView() string {
	rows := m.templates()
	if len(rows) == 0 {
		return mutedStyle.Render("No templates found in SQLite or workspaces.yaml.")
	}
	list := make([]string, 0, len(rows))
	for i, t := range rows {
		cursor := "  "
		if i == m.templateCursor {
			cursor = "> "
		}
		list = append(list, fmt.Sprintf("%s%-30s %-14s %-20s %s", cursor, trunc(templateName(t), 30), trunc(t.Source, 14), trunc(strings.Join(t.TargetKinds, ","), 20), t.Ref))
	}
	detail := "Select a template."
	if t, ok := m.selectedTemplate(); ok {
		detail = templateDetail(t)
	}
	return twoPane("TEMPLATE                       SOURCE         TARGETS              REF", strings.Join(list, "\n"), "DETAIL", detail, m.width)
}

func (m Model) sessionsView() string {
	rep := m.sessions()
	if rep == nil {
		return mutedStyle.Render("No session report loaded.")
	}
	items := m.sessionItems()
	if len(items) == 0 {
		return mutedStyle.Render("No persisted workspaces or managed orphan tmux sessions.")
	}
	list := make([]string, 0, len(items))
	for i, it := range items {
		cursor := "  "
		if i == m.sessionCursor {
			cursor = "> "
		}
		list = append(list, cursor+it.label)
	}
	detail := sessionDetail(rep, m.sessionCursor)
	return twoPane("SESSION CONSISTENCY", strings.Join(list, "\n"), "DETAIL", detail, m.width)
}

func (m Model) helpView() string {
	return strings.Join([]string{
		"Help",
		"",
		"1/2/3/4      switch Home, Workspaces, Templates, Sessions",
		"Tab, h/l     cycle top-level views",
		"j/k          move selection",
		"Enter, i     inspect selected workspace/session",
		"r            refresh all backend reports",
		"o            open selected workspace or template through existing services",
		"a            resume selected workspace through existing services",
		"m            manual target id fallback in template picker",
		"b/left       back in template picker",
		"?            toggle help",
		"q            close help or quit",
		"",
		"Terminal tools are launched in tmux sessions. This TUI is only a control surface.",
	}, "\n")
}

func (m Model) targetPickerView() string {
	p := m.picker
	if p == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Open template %s\n", p.template.Ref)
	switch p.stage {
	case pickerKind:
		b.WriteString("Choose target kind\n")
		for i, k := range p.kinds {
			cursor := "  "
			if i == p.kindCursor {
				cursor = "> "
			}
			fmt.Fprintf(&b, "%s%s (%d known)\n", cursor, k, len(m.targets(k)))
		}
		b.WriteString("\nenter choose  esc cancel")
	case pickerTarget:
		targets := m.targets(p.selectedKind)
		fmt.Fprintf(&b, "Choose %s target\n", p.selectedKind)
		for i, t := range targets {
			cursor := "  "
			if i == p.targetCursor {
				cursor = "> "
			}
			fmt.Fprintf(&b, "%s%-18s %s", cursor, t.ID, t.Label)
			if t.Detail != "" {
				fmt.Fprintf(&b, "  %s", t.Detail)
			}
			b.WriteRune('\n')
		}
		b.WriteString("\nenter open  m manual  b back  esc cancel")
	case pickerManual:
		kind := p.selectedKind
		if kind == "" {
			kind = "(target kind required by service)"
		}
		fmt.Fprintf(&b, "Manual %s target id\n%s\n\nenter open  b back  esc cancel", kind, p.manual)
	}
	return borderStyle.Render(b.String())
}

func (m Model) statusBar() string {
	status := m.status
	if status == "" {
		status = keyHints
	}
	return mutedStyle.Render(status)
}

func twoPane(leftTitle, left, rightTitle, right string, width int) string {
	if width < 80 {
		return leftTitle + "\n" + left + "\n\n" + rightTitle + "\n" + right
	}
	lw := width/2 - 3
	rw := width - lw - 6
	leftBox := borderStyle.Width(lw).Render(leftTitle + "\n" + left)
	rightBox := borderStyle.Width(rw).Render(rightTitle + "\n" + right)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, rightBox)
}

func workspaceDetail(w state.Workspace, last *inspect.WorkspaceView) string {
	var b strings.Builder
	fmt.Fprintf(&b, "id: %s\nname: %s\ntemplate: %s\ntarget: %s/%s\nstatus: %s\nsession: %s\nupdated: %s\n",
		w.ID, w.Name, w.TemplateID, w.TargetType, w.TargetID, w.Status, w.TmuxSession, w.UpdatedAt)
	if w.LastAttachedAt != nil {
		fmt.Fprintf(&b, "last attached: %s\n", *w.LastAttachedAt)
	}
	if w.LastInspectedAt != nil {
		fmt.Fprintf(&b, "last inspected: %s\n", *w.LastInspectedAt)
	}
	if w.StaleReason != nil {
		fmt.Fprintf(&b, "stale reason: %s\n", *w.StaleReason)
	}
	if last != nil && last.WorkspaceID == w.ID {
		fmt.Fprintf(&b, "\ninspect: %s  db/live panes %d/%d\n", last.Class, last.PaneRowsDB, last.PanesTmux)
		for _, n := range last.Notes {
			fmt.Fprintf(&b, "note: %s\n", n)
		}
	}
	return b.String()
}

func templateDetail(t app.TUITemplate) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ref: %s\nlogical id: %s\nrow id: %s\nname: %s\nsource: %s\n", t.Ref, t.LogicalID, emptyDash(t.RowID), t.Name, t.Source)
	if t.SourcePath != "" {
		fmt.Fprintf(&b, "source path: %s\n", t.SourcePath)
	}
	fmt.Fprintf(&b, "targets: %s\ntags: %s\nwindows: %d\npanes: %d\nupdated: %s\n", strings.Join(t.TargetKinds, ", "), strings.Join(t.Tags, ", "), t.Windows, t.Panes, emptyDash(t.UpdatedAt))
	if t.Description != "" {
		fmt.Fprintf(&b, "\n%s\n", t.Description)
	}
	return b.String()
}

func sessionDetail(rep *inspect.SessionsReport, idx int) string {
	if rep == nil {
		return ""
	}
	c := sessionCounts(rep)
	var b strings.Builder
	fmt.Fprintf(&b, "prefix: %s\nhealthy: %d\nstale: %d\ndrifted: %d\norphan tmux: %d\nwarnings: %d\n", rep.SessionPrefix, c.healthy, c.stale, c.drifted, c.orphan, len(rep.Warnings))
	if idx >= 0 && idx < len(rep.Workspaces) {
		w := rep.Workspaces[idx]
		fmt.Fprintf(&b, "\nworkspace: %s\nclass: %s\ntemplate: %s\ntarget: %s\nsession: %s\npanes: %d sqlite / %d tmux\n",
			w.WorkspaceID, w.Class, w.TemplateID, w.Target, w.TmuxSession, w.PaneRowsDB, w.PanesTmux)
		for _, n := range w.Notes {
			fmt.Fprintf(&b, "note: %s\n", n)
		}
		return b.String()
	}
	oidx := idx - len(rep.Workspaces)
	if oidx >= 0 && oidx < len(rep.OrphansTmux) {
		fmt.Fprintf(&b, "\norphan session: %s\n", rep.OrphansTmux[oidx].SessionName)
	}
	return b.String()
}

type counts struct{ healthy, stale, drifted, orphan int }

func sessionCounts(rep *inspect.SessionsReport) counts {
	var c counts
	if rep == nil {
		return c
	}
	for _, w := range rep.Workspaces {
		switch w.Class {
		case inspect.WsHealthy:
			c.healthy++
		case inspect.WsStale:
			c.stale++
		case inspect.WsDrifted:
			c.drifted++
		}
	}
	c.orphan = len(rep.OrphansTmux)
	return c
}

func takeWorkspaces(in []state.Workspace, n int) []state.Workspace {
	if len(in) <= n {
		return in
	}
	return in[:n]
}

func takeTemplates(in []app.TUITemplate, n int) []app.TUITemplate {
	if len(in) <= n {
		return in
	}
	return in[:n]
}

func templateName(t app.TUITemplate) string {
	if t.Name != "" {
		return t.Name
	}
	return t.LogicalID
}

func boolWord(v bool) string {
	if v {
		return "ok"
	}
	return "degraded"
}

func emptyDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func trunc(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n-1] + "..."
}
