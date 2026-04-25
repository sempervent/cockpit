package state

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	_ "modernc.org/sqlite"
)

// Store wraps a SQLite *sql.DB with a fixed schema and repository methods.
type Store struct {
	db *sql.DB
}

// Open creates or opens the state database at path. Parent directories are created as needed.
// Uses WAL mode; driver is "sqlite" (modernc.org/sqlite).
func Open(path string) (*Store, error) {
	if path == "" {
		return nil, fmt.Errorf("state: empty database path")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	} else {
		path = abs
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("state: mkdir %q: %w", filepath.Dir(path), err)
	}
	dbsource := "file:" + filepath.ToSlash(path) + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dbsource)
	if err != nil {
		return nil, fmt.Errorf("state: open %q: %w", path, err)
	}
	db.SetMaxOpenConns(1) // avoid sqlite locking surprises for now
	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.ExecContext(context.Background(), `PRAGMA foreign_keys = ON;`); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := db.PingContext(context.Background()); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("state: ping: %w", err)
	}
	return &Store{db: db}, nil
}

// DB exposes the connection for tests that need to assert schema (avoid in production call sites).
func (s *Store) DB() *sql.DB { return s.db }

// Close releases the store.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) withTx(ctx context.Context, f func(*sql.Tx) error) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("state: begin tx: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback()
			return
		}
		err = tx.Commit()
		if err != nil {
			err = fmt.Errorf("state: commit: %w", err)
		}
	}()
	err = f(tx)
	return err
}

// migrate runs pending migrations. Each migration n is a single DDL transaction.
func migrate(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS _schema (version INTEGER NOT NULL);`); err != nil {
		return fmt.Errorf("state migration: _schema: %w", err)
	}
	var ver int
	if err := db.QueryRow(`SELECT ifnull( (SELECT MAX(version) FROM _schema), 0) `).Scan(&ver); err != nil {
		return err
	}
	versions := make([]int, 0, len(migrations))
	for v := range migrations {
		versions = append(versions, v)
	}
	sort.Ints(versions)
	for _, v := range versions {
		if v <= ver {
			continue
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[v]); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("state migration: apply v%d: %w", v, err)
		}
		if _, err := tx.Exec(`INSERT INTO _schema(version) VALUES(?)`, v); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		ver = v
	}
	return nil
}

var migrations = map[int]string{
	1: `
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS workspaces (
	id TEXT NOT NULL PRIMARY KEY,
	name TEXT NOT NULL,
	template_id TEXT NOT NULL,
	target_type TEXT NOT NULL,
	target_id TEXT NOT NULL,
	tmux_session TEXT NOT NULL,
	status TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	last_attached_at TEXT
);

CREATE TABLE IF NOT EXISTS pane_bindings (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
	tmux_window_id TEXT NOT NULL,
	tmux_pane_id TEXT NOT NULL,
	tool_id TEXT NOT NULL,
	target_type TEXT,
	target_id TEXT,
	command TEXT,
	status TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	UNIQUE(workspace_id, tmux_pane_id)
);
CREATE INDEX IF NOT EXISTS idx_pane_workspace ON pane_bindings(workspace_id);

CREATE TABLE IF NOT EXISTS workspace_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
	event_type TEXT NOT NULL,
	message TEXT,
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_events_ws ON workspace_events(workspace_id, created_at);

CREATE UNIQUE INDEX IF NOT EXISTS uq_workspaces_template_target
	ON workspaces (template_id, target_type, target_id);
`,
	2: `
ALTER TABLE workspaces ADD COLUMN last_inspected_at TEXT;
ALTER TABLE workspaces ADD COLUMN stale_reason TEXT;
ALTER TABLE workspaces ADD COLUMN reconcile_note TEXT;
`,
	3: `
CREATE TABLE IF NOT EXISTS templates (
	id TEXT NOT NULL PRIMARY KEY,
	name TEXT NOT NULL,
	source_format TEXT NOT NULL,
	source_path TEXT,
	schema_version INTEGER NOT NULL DEFAULT 1,
	canonical_json TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	hash TEXT NOT NULL,
	is_builtin INTEGER NOT NULL DEFAULT 0,
	is_imported INTEGER NOT NULL DEFAULT 1,
	raw_source TEXT
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_templates_hash ON templates(hash);
CREATE INDEX IF NOT EXISTS idx_templates_name ON templates(name);
`,
	4: `
ALTER TABLE templates ADD COLUMN logical_id TEXT NOT NULL DEFAULT '';
UPDATE templates SET logical_id = COALESCE(NULLIF(TRIM(CAST(json_extract(canonical_json, '$.id') AS TEXT)), ''), '')
  WHERE canonical_json != '' AND json_valid(canonical_json);
CREATE INDEX IF NOT EXISTS idx_templates_logical_id ON templates(logical_id);
`,
}

// now is injectable in tests
var now = time.Now

func rfc(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func nullStr(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

func scanNullStr(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	v := s.String
	return &v
}
