// Package inspect correlates SQLite workspace state, config, and live tmux for reporting and safe repair.
package inspect

// WorkspaceClass is derived consistency, not a stored [state.Workspace.Status] alone.
type WorkspaceClass string

const (
	// WsHealthy means DB row, tmux session, and pane bindings are consistent (counts + pane ids in tmux).
	WsHealthy WorkspaceClass = "healthy"
	// WsStale means a persisted row references a missing tmux session; row may already say stale.
	WsStale WorkspaceClass = "stale"
	// WsOrphanTmux is only for tmux-only side — used in [TmuxOrphan] not [WorkspaceView].
	WsOrphanTmux WorkspaceClass = "orphaned-tmux"
	// WsDrifted means tmux is present but pane data does not line up (counts, extra panes, or dead bindings).
	WsDrifted WorkspaceClass = "drifted"
)

// PaneClass describes one binding row and/or a live tmux pane row.
type PaneClass string

const (
	PnHealthy        PaneClass = "healthy"
	PnMissingTmux    PaneClass = "missing-tmux-pane"
	PnUnboundTmux    PaneClass = "unknown-tmux-pane"
	PnWindowMismatch PaneClass = "window-mismatch" // not used in v1; reserved
)

// WorkspaceView is a correlated snapshot for one persisted workspace.
type WorkspaceView struct {
	WorkspaceID string
	Class       WorkspaceClass
	Notes       []string

	TemplateID  string
	Target      string
	TmuxSession string
	DBStatus    string

	HasTmux      bool
	PaneRowsDB   int
	PanesTmux    int
	LivePanes    map[string]struct{} // from tmux: pane_id set; empty if !HasTmux

	Rows []PaneView
}

// PaneView compares one pane_binding row to tmux, when known.
type PaneView struct {
	BindingID  int64
	ToolID     string
	Window     string
	PaneInDB   string
	Class      PaneClass
	StillInTmux bool
}

// TmuxOrphan is a running session with the app session prefix and no [state.Workspace] with that TmuxSession.
type TmuxOrphan struct {
	SessionName string
	Class       WorkspaceClass // WsOrphanTmux
}

// SessionsReport is the result of "inspect sessions".
type SessionsReport struct {
	SessionPrefix string
	Workspaces    []WorkspaceView
	OrphansTmux   []TmuxOrphan
	Warnings      []string
}

// Counts is a small aggregate for [doctor] and one-line health.
type Counts struct {
	Workspaces   int
	Healthy      int
	Stale        int
	Drifted      int
	OrphanTmux  int
	StateErr     string
	TmuxErr      string
}
