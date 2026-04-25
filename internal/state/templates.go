package state

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// StoredTemplate is a persisted normalized template row.
type StoredTemplate struct {
	ID             string
	LogicalID      string
	Name           string
	SourceFormat   string
	SourcePath     *string
	SchemaVersion  int
	CanonicalJSON  string
	CreatedAt      string
	UpdatedAt      string
	Hash           string
	IsBuiltin      bool
	IsImported     bool
	RawSource      *string
}

// GetTemplateByHash returns id if a row with this content hash exists.
func (s *Store) GetTemplateByHash(ctx context.Context, hash string) (id string, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT id FROM templates WHERE hash = ? LIMIT 1`, hash).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("state: template by hash: %w", err)
	}
	return id, nil
}

// UpsertImportedTemplate inserts or updates by hash; returns the stable row id.
func (s *Store) UpsertImportedTemplate(ctx context.Context, row StoredTemplate) (string, error) {
	if row.Hash == "" || row.CanonicalJSON == "" {
		return "", fmt.Errorf("state: template hash and canonical_json are required")
	}
	if row.LogicalID == "" {
		return "", fmt.Errorf("state: logical_id is required for template rows")
	}
	existing, err := s.GetTemplateByHash(ctx, row.Hash)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return "", err
	}
	if err == nil {
		_, e := s.db.ExecContext(ctx, `
UPDATE templates SET name=?, logical_id=?, source_format=?, source_path=?, schema_version=?, canonical_json=?,
  updated_at=?, is_imported=1, raw_source=COALESCE(?, raw_source)
WHERE id=?`,
			row.Name, row.LogicalID, row.SourceFormat, nullStr(row.SourcePath), row.SchemaVersion, row.CanonicalJSON,
			row.UpdatedAt, nullStr(row.RawSource), existing)
		if e != nil {
			return "", fmt.Errorf("state: update template: %w", e)
		}
		return existing, nil
	}
	_, e := s.db.ExecContext(ctx, `
INSERT INTO templates (id, logical_id, name, source_format, source_path, schema_version, canonical_json, created_at, updated_at, hash, is_builtin, is_imported, raw_source)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		row.ID, row.LogicalID, row.Name, row.SourceFormat, nullStr(row.SourcePath), row.SchemaVersion, row.CanonicalJSON,
		row.CreatedAt, row.UpdatedAt, row.Hash, boolInt(row.IsBuiltin), boolInt(row.IsImported), nullStr(row.RawSource))
	if e != nil {
		return "", fmt.Errorf("state: insert template: %w", e)
	}
	return row.ID, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ListTemplates returns all template rows (builtin + imported).
func (s *Store) ListTemplates(ctx context.Context) ([]StoredTemplate, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, logical_id, name, source_format, source_path, schema_version, canonical_json, created_at, updated_at, hash, is_builtin, is_imported, raw_source
FROM templates ORDER BY logical_id, name`)
	if err != nil {
		return nil, fmt.Errorf("state: list templates: %w", err)
	}
	defer rows.Close()
	return scanTemplateRows(rows)
}

// ListTemplatesByLogicalID returns all rows whose logical_id equals the argument (may be 0, 1, or many).
func (s *Store) ListTemplatesByLogicalID(ctx context.Context, logicalID string) ([]StoredTemplate, error) {
	if logicalID == "" {
		return nil, nil
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, logical_id, name, source_format, source_path, schema_version, canonical_json, created_at, updated_at, hash, is_builtin, is_imported, raw_source
FROM templates WHERE logical_id = ? ORDER BY updated_at DESC`, logicalID)
	if err != nil {
		return nil, fmt.Errorf("state: list templates by logical_id: %w", err)
	}
	defer rows.Close()
	return scanTemplateRows(rows)
}

func scanTemplateRows(rows *sql.Rows) ([]StoredTemplate, error) {
	var out []StoredTemplate
	for rows.Next() {
		var r StoredTemplate
		var sp, rs sql.NullString
		var ib, ii int
		if err := rows.Scan(&r.ID, &r.LogicalID, &r.Name, &r.SourceFormat, &sp, &r.SchemaVersion, &r.CanonicalJSON, &r.CreatedAt, &r.UpdatedAt, &r.Hash, &ib, &ii, &rs); err != nil {
			return nil, err
		}
		r.SourcePath = scanNullStr(sp)
		r.RawSource = scanNullStr(rs)
		r.IsBuiltin = ib != 0
		r.IsImported = ii != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetTemplate returns one row by primary id.
func (s *Store) GetTemplate(ctx context.Context, id string) (StoredTemplate, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT id, logical_id, name, source_format, source_path, schema_version, canonical_json, created_at, updated_at, hash, is_builtin, is_imported, raw_source
FROM templates WHERE id = ?`, id)
	var r StoredTemplate
	var sp, rs sql.NullString
	var ib, ii int
	if err := row.Scan(&r.ID, &r.LogicalID, &r.Name, &r.SourceFormat, &sp, &r.SchemaVersion, &r.CanonicalJSON, &r.CreatedAt, &r.UpdatedAt, &r.Hash, &ib, &ii, &rs); err == sql.ErrNoRows {
		return StoredTemplate{}, ErrNotFound
	} else if err != nil {
		return StoredTemplate{}, fmt.Errorf("state: get template: %w", err)
	}
	r.SourcePath = scanNullStr(sp)
	r.RawSource = scanNullStr(rs)
	r.IsBuiltin = ib != 0
	r.IsImported = ii != 0
	return r, nil
}

// GetTemplateCanonicalJSON returns canonical_json bytes for id.
func (s *Store) GetTemplateCanonicalJSON(ctx context.Context, id string) ([]byte, error) {
	r, err := s.GetTemplate(ctx, id)
	if err != nil {
		return nil, err
	}
	return []byte(r.CanonicalJSON), nil
}
