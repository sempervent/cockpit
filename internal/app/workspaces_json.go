package app

import "github.com/joshuagrant/cockpit/internal/state"

// WorkspaceListJSON is the `workspace list --json` output.
type WorkspaceListJSON struct {
	Command    string           `json:"command"`
	Count      int              `json:"count"`
	Workspaces []WorkspaceRowJ  `json:"workspaces"`
}

// WorkspaceRowJ is one persisted row with stable json field names.
type WorkspaceRowJ struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	TemplateID      string  `json:"template_id"`
	TargetType      string  `json:"target_type"`
	TargetID        string  `json:"target_id"`
	TmuxSession     string  `json:"tmux_session"`
	Status          string  `json:"status"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
	LastAttachedAt  *string `json:"last_attached_at,omitempty"`
	LastInspectedAt *string `json:"last_inspected_at,omitempty"`
	StaleReason     *string `json:"stale_reason,omitempty"`
	ReconcileNote   *string `json:"reconcile_note,omitempty"`
}

// NewWorkspaceListJSON maps sqlite rows to JSON.
func NewWorkspaceListJSON(rows []state.Workspace) *WorkspaceListJSON {
	out := &WorkspaceListJSON{Command: "workspace list", Workspaces: nil, Count: 0}
	if len(rows) == 0 {
		return out
	}
	for _, w := range rows {
		out.Workspaces = append(out.Workspaces, WorkspaceRowJ{
			ID: w.ID, Name: w.Name, TemplateID: w.TemplateID, TargetType: w.TargetType, TargetID: w.TargetID,
			TmuxSession: w.TmuxSession, Status: w.Status, CreatedAt: w.CreatedAt, UpdatedAt: w.UpdatedAt,
			LastAttachedAt: w.LastAttachedAt, LastInspectedAt: w.LastInspectedAt, StaleReason: w.StaleReason, ReconcileNote: w.ReconcileNote,
		})
	}
	out.Count = len(out.Workspaces)
	return out
}
