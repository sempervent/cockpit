// Package state persists blackframe runtime data in SQLite (workspaces, pane ownership, events).
// No ORM: explicit SQL, small migrations, contextual errors.
package state

import "errors"

// ErrNotFound is returned when a row lookup misses (e.g. workspace id).
var ErrNotFound = errors.New("state: not found")

// Workspace is a persisted homelab workspace record.
type Workspace struct {
	ID              string
	Name            string
	TemplateID      string
	TargetType      string
	TargetID        string
	TmuxSession     string
	Status          string
	CreatedAt       string
	UpdatedAt       string
	LastAttachedAt  *string
	LastInspectedAt *string
	// StaleReason is set when status is stale (e.g. tmux session missing).
	StaleReason *string
	// ReconcileNote is a short last repair / inspect summary (not a log — see workspace_events).
	ReconcileNote *string
}

// PaneBinding records which tmux pane ran which tool for a workspace.
type PaneBinding struct {
	ID           int64
	WorkspaceID  string
	TmuxWindowID string
	TmuxPaneID   string
	ToolID       string
	TargetType   *string
	TargetID     *string
	Command      *string
	Status       string
	CreatedAt    string
	UpdatedAt    string
}

// WorkspaceEvent is a lightweight audit row.
type WorkspaceEvent struct {
	ID          int64
	WorkspaceID string
	EventType   string
	Message     string
	CreatedAt   string
}

// Well-known [Workspace.Status] values.
const (
	StatusActive   = "active"
	StatusStale    = "stale"
	StatusArchived = "archived"
)

// Well-known [PaneBinding.Status] values.
const (
	PaneStatusOK    = "ok"
	PaneStatusGone  = "gone"
	PaneStatusStale = "stale"
)
