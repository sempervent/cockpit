package state

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigrationV3TemplatesTable(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "tpl.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	var v int
	if err := st.DB().QueryRow(`SELECT ifnull( (SELECT MAX(version) FROM _schema), 0)`).Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v < 3 {
		t.Fatalf("expected migration >= 3 for templates table, got %d", v)
	}
	var n int
	if err := st.DB().QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='templates'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("templates table missing: n=%d err=%v", n, err)
	}
	rows, err := st.ListTemplates(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("expected no templates, got %d", len(rows))
	}
}
