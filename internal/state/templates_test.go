package state

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigrationTemplatesTableAndLogicalIDColumn(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "tpl.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	var v int
	if err := st.DB().QueryRow(`SELECT ifnull( (SELECT MAX(version) FROM _schema), 0)`).Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v < 4 {
		t.Fatalf("expected migration >= 4 (templates.logical_id), got %d", v)
	}
	var n int
	if err := st.DB().QueryRow(`SELECT COUNT(*) FROM pragma_table_info('templates') WHERE name='logical_id'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("logical_id column missing: n=%d err=%v", n, err)
	}
	rows, err := st.ListTemplates(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Fatalf("expected no templates, got %d", len(rows))
	}
}
