// JSON response shapes for `blackframe --json` (stable for scripts / future TUI).
package inspect

import (
	"sort"

	"github.com/joshuagrant/cockpit/internal/state"
	"github.com/joshuagrant/cockpit/internal/tmux"
)

// SessionsInspectionJSON is the payload for `inspect sessions --json`.
type SessionsInspectionJSON struct {
	Command         string            `json:"command"`
	SessionPrefix   string            `json:"session_prefix"`
	Summary         SessionSummary    `json:"summary"`
	Workspaces      []WorkspaceInJSON `json:"workspaces"`
	OrphanSessions  []string          `json:"orphan_sessions"`
	OrphanMetadata  []TmuxOrphan     `json:"orphan_metadata,omitempty"`
	Warnings        []string          `json:"warnings,omitempty"`
}

// SessionSummary holds aggregate counts.
type SessionSummary struct {
	WorkspaceRows int `json:"workspace_rows"`
	OrphanTmux    int `json:"orphan_tmux"`
	WarningCount  int `json:"warning_count"`
}

// WorkspaceInJSON is [WorkspaceView] with JSON-friendly pane id lists.
type WorkspaceInJSON struct {
	WorkspaceID string            `json:"workspace_id"`
	Class       WorkspaceClass     `json:"class"`
	Notes       []string           `json:"notes,omitempty"`
	TemplateID  string            `json:"template_id"`
	Target      string            `json:"target"`
	TmuxSession string            `json:"tmux_session"`
	DBStatus    string            `json:"db_status"`
	HasTmux     bool              `json:"has_tmux_session"`
	PaneRowsDB  int               `json:"pane_rows_sqlite"`
	PanesTmux   int               `json:"panes_tmux"`
	LivePaneIds []string         `json:"live_pane_ids,omitempty"`
	Panes       []PaneRowJ       `json:"panes"`
}

// PaneRowJ is [PaneView] with stable json field names.
type PaneRowJ struct {
	BindingID    int64     `json:"binding_id"`
	ToolID       string    `json:"tool_id"`
	Window       string    `json:"window_index"`
	PaneInDB     string    `json:"pane_id_in_db"`
	Class        PaneClass `json:"class"`
	StillInTmux  bool      `json:"still_in_tmux"`
}

// WorkspaceInspectJSON is the payload for `inspect workspace <id> --json`.
type WorkspaceInspectJSON struct {
	Command   string            `json:"command"`
	Workspace *WorkspaceStateJSON `json:"workspace"`
	Bindings  []PaneBindingJ   `json:"pane_bindings"`
	Correlate WorkspaceInJSON  `json:"correlation"`
	LiveTmux  *TmuxViewJSON    `json:"live_tmux,omitempty"`
}

// PaneBindingJ mirrors [state.PaneBinding] with json tags.
type PaneBindingJ struct {
	ID            int64   `json:"id"`
	WorkspaceID   string  `json:"workspace_id"`
	TmuxWindowID  string  `json:"tmux_window_id"`
	TmuxPaneID    string  `json:"tmux_pane_id"`
	ToolID        string  `json:"tool_id"`
	TargetType    *string `json:"target_type,omitempty"`
	TargetID      *string `json:"target_id,omitempty"`
	Command       *string `json:"command,omitempty"`
	Status        string  `json:"status"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

// WorkspaceStateJSON is persisted [state.Workspace] for JSON.
type WorkspaceStateJSON struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	TemplateID         string  `json:"template_id"`
	TargetType         string  `json:"target_type"`
	TargetID           string  `json:"target_id"`
	TmuxSession        string  `json:"tmux_session"`
	Status             string  `json:"status"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
	LastAttachedAt     *string `json:"last_attached_at,omitempty"`
	LastInspectedAt     *string `json:"last_inspected_at,omitempty"`
	StaleReason        *string `json:"stale_reason,omitempty"`
	ReconcileNote      *string `json:"reconcile_note,omitempty"`
}

// NewSessionsInspectionJSON maps a [SessionsReport] to JSON structs.
func NewSessionsInspectionJSON(rep *SessionsReport) *SessionsInspectionJSON {
	if rep == nil {
		return &SessionsInspectionJSON{Command: "inspect sessions"}
	}
	out := &SessionsInspectionJSON{
		Command:         "inspect sessions",
		SessionPrefix:   rep.SessionPrefix,
		OrphanSessions:  make([]string, 0, len(rep.OrphansTmux)),
		OrphanMetadata:  append([]TmuxOrphan(nil), rep.OrphansTmux...),
		Warnings:        append([]string(nil), rep.Warnings...),
	}
	for _, o := range rep.OrphansTmux {
		out.OrphanSessions = append(out.OrphanSessions, o.SessionName)
	}
	for _, w := range rep.Workspaces {
		out.Workspaces = append(out.Workspaces, viewToJSON(w))
	}
	out.Summary = SessionSummary{
		WorkspaceRows: len(rep.Workspaces),
		OrphanTmux:     len(out.OrphanSessions),
		WarningCount:   len(rep.Warnings),
	}
	return out
}

// NewWorkspaceInspectJSON builds a response from the persisted row, bindings, and [WorkspaceView], optionally including a live session snapshot.
func NewWorkspaceInspectJSON(ws state.Workspace, binds []state.PaneBinding, v WorkspaceView, live *tmux.LiveSession) *WorkspaceInspectJSON {
	js := &WorkspaceInspectJSON{
		Command:   "inspect workspace",
		Workspace: workspaceToStateJSON(&ws),
		Bindings:  toPaneJ(binds),
		Correlate: viewToJSON(v),
	}
	if live != nil {
		js.LiveTmux = LiveSessionToViewJSON(live)
	}
	return js
}

func toPaneJ(binds []state.PaneBinding) []PaneBindingJ {
	var out []PaneBindingJ
	for _, p := range binds {
		out = append(out, PaneBindingJ{
			ID: p.ID, WorkspaceID: p.WorkspaceID, TmuxWindowID: p.TmuxWindowID, TmuxPaneID: p.TmuxPaneID, ToolID: p.ToolID,
			TargetType: p.TargetType, TargetID: p.TargetID, Command: p.Command, Status: p.Status, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
		})
	}
	return out
}

func workspaceToStateJSON(w *state.Workspace) *WorkspaceStateJSON {
	if w == nil {
		return nil
	}
	return &WorkspaceStateJSON{
		ID: w.ID, Name: w.Name, TemplateID: w.TemplateID, TargetType: w.TargetType, TargetID: w.TargetID,
		TmuxSession: w.TmuxSession, Status: w.Status, CreatedAt: w.CreatedAt, UpdatedAt: w.UpdatedAt,
		LastAttachedAt: w.LastAttachedAt, LastInspectedAt: w.LastInspectedAt, StaleReason: w.StaleReason, ReconcileNote: w.ReconcileNote,
	}
}

func viewToJSON(v WorkspaceView) WorkspaceInJSON {
	ids := livePaneIDList(v)
	pj := make([]PaneRowJ, 0, len(v.Rows))
	for _, r := range v.Rows {
		pj = append(pj, PaneRowJ{BindingID: r.BindingID, ToolID: r.ToolID, Window: r.Window, PaneInDB: r.PaneInDB, Class: r.Class, StillInTmux: r.StillInTmux})
	}
	return WorkspaceInJSON{
		WorkspaceID: v.WorkspaceID, Class: v.Class, Notes: v.Notes, TemplateID: v.TemplateID, Target: v.Target,
		TmuxSession: v.TmuxSession, DBStatus: v.DBStatus, HasTmux: v.HasTmux, PaneRowsDB: v.PaneRowsDB, PanesTmux: v.PanesTmux,
		LivePaneIds: ids, Panes: pj,
	}
}

func livePaneIDList(v WorkspaceView) []string {
	if v.LivePanes == nil {
		return nil
	}
	var s []string
	for k := range v.LivePanes {
		s = append(s, k)
	}
	sort.Strings(s)
	return s
}

// RepairRebindJSON is a simple outcome for rebind.
type RepairRebindJSON struct {
	Command     string `json:"command"`
	Action      string `json:"action"`
	OK          bool   `json:"ok"`
	Message     string `json:"message"`
	WorkspaceID string `json:"workspace_id"`
}

// RepairMarkStaleJSON marks stale.
type RepairMarkStaleJSON struct {
	Command     string `json:"command"`
	Action      string `json:"action"`
	OK          bool   `json:"ok"`
	WorkspaceID string `json:"workspace_id"`
	Reason      string `json:"reason,omitempty"`
}

// OrphanListJSON is `repair orphan-sessions --list`.
type OrphanListJSON struct {
	Command string   `json:"command"`
	Orphans []string `json:"orphan_sessions"`
}

// OrphanRemoveJSON is a kill outcome.
type OrphanRemoveJSON struct {
	Command       string `json:"command"`
	Action        string `json:"action"`
	OK            bool   `json:"ok"`
	SessionKilled string `json:"session_killed"`
}

// TmuxViewJSON is live session (optional) for one workspace in JSON.
// Used when extending inspect workspace with raw tmux.
type TmuxViewJSON struct {
	Session   string         `json:"session"`
	Windows  []TmuxWindowJSON `json:"windows"`
}

// TmuxWindowJSON lists panes for one window.
type TmuxWindowJSON struct {
	WindowID    string         `json:"window_id"`
	WindowIndex string         `json:"window_index"`
	WindowName  string         `json:"window_name"`
	Panes      []tmux.PaneInfo `json:"panes"`
}

// LiveSessionToViewJSON converts a [tmux.LiveSession] for deep JSON (optional use).
func LiveSessionToViewJSON(l *tmux.LiveSession) *TmuxViewJSON {
	if l == nil {
		return nil
	}
	v := &TmuxViewJSON{Session: l.SessionName, Windows: make([]TmuxWindowJSON, 0, len(l.Windows))}
	for _, w := range l.Windows {
		panes := make([]tmux.PaneInfo, len(w.Panes))
		copy(panes, w.Panes)
		v.Windows = append(v.Windows, TmuxWindowJSON{
			WindowID: w.WindowID, WindowIndex: w.WindowIndex, WindowName: w.WindowName, Panes: panes,
		})
	}
	return v
}
