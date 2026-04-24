package state

import (
	"context"
	"database/sql"
	"fmt"
)

// CreateWorkspace inserts a new workspace record.
func (s *Store) CreateWorkspace(ctx context.Context, w Workspace) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO workspaces (id, name, template_id, target_type, target_id, tmux_session, status, created_at, updated_at, last_attached_at)
		VALUES (?,?,?,?,?,?,?,?,?,?)`,
		w.ID, w.Name, w.TemplateID, w.TargetType, w.TargetID, w.TmuxSession, w.Status,
		w.CreatedAt, w.UpdatedAt, nullStr(w.LastAttachedAt),
	)
	if err != nil {
		return fmt.Errorf("state: create workspace %q: %w", w.ID, err)
	}
	return nil
}

// GetWorkspace returns a workspace by id or an error.
func (s *Store) GetWorkspace(ctx context.Context, id string) (Workspace, error) {
	if id == "" {
		return Workspace{}, fmt.Errorf("state: get workspace: empty id")
	}
	var w Workspace
	var last sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, template_id, target_type, target_id, tmux_session, status, created_at, updated_at, last_attached_at
		FROM workspaces WHERE id = ?`, id).Scan(
		&w.ID, &w.Name, &w.TemplateID, &w.TargetType, &w.TargetID, &w.TmuxSession, &w.Status, &w.CreatedAt, &w.UpdatedAt, &last,
	)
	if err == sql.ErrNoRows {
		return Workspace{}, fmt.Errorf("%w: workspace id %q", ErrNotFound, id)
	}
	if err != nil {
		return Workspace{}, fmt.Errorf("state: get workspace %q: %w", id, err)
	}
	w.LastAttachedAt = scanNullStr(last)
	return w, nil
}

// GetWorkspaceByTemplateTarget returns a workspace for (template_id, target_type, target_id) if one exists, else an error.
func (s *Store) GetWorkspaceByTemplateTarget(ctx context.Context, templateID, targetType, targetID string) (Workspace, error) {
	var w Workspace
	var last sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, template_id, target_type, target_id, tmux_session, status, created_at, updated_at, last_attached_at
		FROM workspaces WHERE template_id = ? AND target_type = ? AND target_id = ?
		ORDER BY created_at ASC LIMIT 1`, templateID, targetType, targetID).Scan(
		&w.ID, &w.Name, &w.TemplateID, &w.TargetType, &w.TargetID, &w.TmuxSession, &w.Status, &w.CreatedAt, &w.UpdatedAt, &last,
	)
	if err == sql.ErrNoRows {
		return Workspace{}, fmt.Errorf("%w: template %q / %s / %q", ErrNotFound, templateID, targetType, targetID)
	}
	if err != nil {
		return Workspace{}, fmt.Errorf("state: query workspace by target: %w", err)
	}
	w.LastAttachedAt = scanNullStr(last)
	return w, nil
}

// ListWorkspaces returns all workspaces, newest [Workspace.UpdatedAt] first.
func (s *Store) ListWorkspaces(ctx context.Context) ([]Workspace, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, template_id, target_type, target_id, tmux_session, status, created_at, updated_at, last_attached_at
		FROM workspaces ORDER BY updated_at DESC, id`)
	if err != nil {
		return nil, fmt.Errorf("state: list workspaces: %w", err)
	}
	defer rows.Close()
	return scanWorkspaceRows(rows)
}

func scanWorkspaceRows(rows *sql.Rows) ([]Workspace, error) {
	var out []Workspace
	for rows.Next() {
		var w Workspace
		var last sql.NullString
		if err := rows.Scan(&w.ID, &w.Name, &w.TemplateID, &w.TargetType, &w.TargetID, &w.TmuxSession, &w.Status, &w.CreatedAt, &w.UpdatedAt, &last); err != nil {
			return nil, err
		}
		w.LastAttachedAt = scanNullStr(last)
		out = append(out, w)
	}
	return out, rows.Err()
}

// UpdateWorkspaceStatus sets status and updated_at.
func (s *Store) UpdateWorkspaceStatus(ctx context.Context, id, status, updatedAt string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE workspaces SET status = ?, updated_at = ? WHERE id = ?`, status, updatedAt, id)
	if err != nil {
		return fmt.Errorf("state: update status %q: %w", id, err)
	}
	return nil
}

// TouchLastAttached sets last_attached_at and updated_at.
func (s *Store) TouchLastAttached(ctx context.Context, id, updatedAt, attachedAt string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE workspaces SET last_attached_at = ?, updated_at = ? WHERE id = ?`, attachedAt, updatedAt, id)
	if err != nil {
		return fmt.Errorf("state: touch last attached %q: %w", id, err)
	}
	return nil
}

// UpdateWorkspaceTmuxSession updates the tmux session name (e.g. after a repair rebuild).
func (s *Store) UpdateWorkspaceTmuxSession(ctx context.Context, id, tmuxSession, updatedAt string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE workspaces SET tmux_session = ?, updated_at = ? WHERE id = ?`, tmuxSession, updatedAt, id)
	if err != nil {
		return fmt.Errorf("state: update tmux session for %q: %w", id, err)
	}
	return nil
}

// WorkspaceIDExists reports whether a workspace with this id is already stored.
func (s *Store) WorkspaceIDExists(ctx context.Context, id string) (bool, error) {
	var c int
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM workspaces WHERE id = ?`, id).Scan(&c)
	if err != nil {
		return false, err
	}
	return c > 0, nil
}

// appendEvent is low-level; prefer AddWorkspaceEvent
func (s *Store) appendEvent(ctx context.Context, tx *sql.Tx, wID, typ, msg, at string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO workspace_events (workspace_id, event_type, message, created_at) VALUES (?,?,?,?)`, wID, typ, nullStr0(msg), at)
	if err != nil {
		return fmt.Errorf("state: append event: %w", err)
	}
	return nil
}

// AddWorkspaceEvent writes an audit event (outside a tx wrapper).
func (s *Store) AddWorkspaceEvent(ctx context.Context, wID, typ, msg string) error {
	at := rfc(now())
	_, err := s.db.ExecContext(ctx, `INSERT INTO workspace_events (workspace_id, event_type, message, created_at) VALUES (?,?,?,?)`, wID, typ, nullStr0(msg), at)
	if err != nil {
		return fmt.Errorf("state: add event: %w", err)
	}
	return nil
}

func nullStr0(m string) any {
	if m == "" {
		return nil
	}
	return m
}

// DeletePaneBindingsByWorkspace removes pane rows before relaunching a layout.
func (s *Store) DeletePaneBindingsByWorkspace(ctx context.Context, workspaceID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM pane_bindings WHERE workspace_id = ?`, workspaceID)
	if err != nil {
		return fmt.Errorf("state: delete panes for %q: %w", workspaceID, err)
	}
	return nil
}

// InsertPaneBinding adds a single pane record.
func (s *Store) InsertPaneBinding(ctx context.Context, p PaneBinding) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO pane_bindings (workspace_id, tmux_window_id, tmux_pane_id, tool_id, target_type, target_id, command, status, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?)`,
		p.WorkspaceID, p.TmuxWindowID, p.TmuxPaneID, p.ToolID, nullStr(p.TargetType), nullStr(p.TargetID), nullStr(p.Command), p.Status, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return 0, fmt.Errorf("state: insert pane binding: %w", err)
	}
	return res.LastInsertId()
}

// ListPaneBindingsByWorkspace returns pane records for a workspace, stable order.
func (s *Store) ListPaneBindingsByWorkspace(ctx context.Context, id string) ([]PaneBinding, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, workspace_id, tmux_window_id, tmux_pane_id, tool_id, target_type, target_id, command, status, created_at, updated_at
		FROM pane_bindings WHERE workspace_id = ? ORDER BY id`, id)
	if err != nil {
		return nil, fmt.Errorf("state: list panes: %w", err)
	}
	defer rows.Close()
	return scanPanes(rows)
}

func scanPanes(rows *sql.Rows) ([]PaneBinding, error) {
	var out []PaneBinding
	for rows.Next() {
		var p PaneBinding
		var ttype, tid, cmd sql.NullString
		if err := rows.Scan(&p.ID, &p.WorkspaceID, &p.TmuxWindowID, &p.TmuxPaneID, &p.ToolID, &ttype, &tid, &cmd, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.TargetType = scanNullStr(ttype)
		p.TargetID = scanNullStr(tid)
		if cmd.Valid {
			s := cmd.String
			p.Command = &s
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
