package inspect

import (
	"fmt"
	"strings"
)

// FormatSessionsReport is line-oriented text for [SessionsReport].
func FormatSessionsReport(r *SessionsReport) string {
	if r == nil {
		return ""
	}
	var b strings.Builder
	_, _ = b.WriteString("session prefix: " + r.SessionPrefix + "\n\n")
	_, _ = b.WriteString("== persisted workspaces (vs tmux) ==\n")
	if len(r.Workspaces) == 0 {
		_, _ = b.WriteString("  (none in SQLite)\n\n")
	} else {
		_, _ = b.WriteString(fmt.Sprintf("%-22s  %-9s  %-4s/%-4s  %s  %s\n", "id", "class", "pDB", "pTmx", "template", "tmux session"))
		for _, w := range r.Workspaces {
			_, _ = b.WriteString(fmt.Sprintf("%-22s  %-9s  %4d/%-4d  %-10s  %s\n",
				trunc(w.WorkspaceID, 22), w.Class, w.PaneRowsDB, w.PanesTmux, trunc(w.TemplateID, 10), w.TmuxSession))
		}
		_, _ = b.WriteRune('\n')
	}
	if len(r.OrphansTmux) > 0 {
		_, _ = b.WriteString("== orphan tmux sessions (prefix match, not in sqlite) ==\n")
		for _, o := range r.OrphansTmux {
			_, _ = b.WriteString("  " + o.SessionName + "\n")
		}
		_, _ = b.WriteRune('\n')
	} else {
		_, _ = b.WriteString("== orphan tmux: none (or scan skipped) ==\n\n")
	}
	if len(r.Warnings) > 0 {
		_, _ = b.WriteString("warnings:\n")
		for _, s := range r.Warnings {
			_, _ = b.WriteString("  - " + s + "\n")
		}
	}
	return b.String()
}

// FormatWorkspace is detailed output for a single [WorkspaceView].
func FormatWorkspace(v WorkspaceView) string {
	if v.WorkspaceID == "" {
		return ""
	}
	var b strings.Builder
	_, _ = fmt.Fprintf(&b, "workspace: %s\n", v.WorkspaceID)
	_, _ = fmt.Fprintf(&b, "class:     %s  (db status: %s)\n", v.Class, v.DBStatus)
	_, _ = fmt.Fprintf(&b, "template:  %s  target: %s\n", v.TemplateID, v.Target)
	_, _ = fmt.Fprintf(&b, "session:   %q  (tmux: %v)\n", v.TmuxSession, v.HasTmux)
	_, _ = fmt.Fprintf(&b, "panes:     %d in sqlite, %d in live tmux\n", v.PaneRowsDB, v.PanesTmux)
	for _, n := range v.Notes {
		_, _ = fmt.Fprintf(&b, "note:      %s\n", n)
	}
	if len(v.Rows) > 0 {
		_, _ = b.WriteString("\npanes (bindings vs live):\n")
		for _, r := range v.Rows {
			_, _ = fmt.Fprintf(&b, "  %-3s  bind %3d  tool %-10s  window %s  pane_in_db %s  %s\n", r.Class, r.BindingID, r.ToolID, r.Window, r.PaneInDB, yesNo(r.StillInTmux))
		}
	} else {
		_, _ = b.WriteString("\n(no per-pane detail)\n")
	}
	return b.String()
}

func yesNo(t bool) string {
	if t {
		return "in_tmux"
	}
	return "not_in_tmux"
}

func trunc(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}