package state

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestOpenMigrateAndWorkspace(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "s.db")
	st, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now().UTC().Format(time.RFC3339)
	w := Workspace{
		ID: "t1", Name: "n", TemplateID: "tmpl", TargetType: "host", TargetID: "a",
		TmuxSession: "bf-t1", Status: StatusActive, CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateWorkspace(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	g, err := st.GetWorkspace(context.Background(), "t1")
	if err != nil || g.ID != "t1" {
		t.Fatalf("get: %#v, %v", g, err)
	}
	rows, err := st.ListWorkspaces(context.Background())
	if err != nil || len(rows) != 1 {
		t.Fatalf("list: %v, %d", err, len(rows))
	}
}

func TestSchemaMigrationV2Columns(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	var v int
	_ = st.DB().QueryRow("SELECT ifnull( (SELECT MAX(version) FROM _schema), 0)").Scan(&v)
	if v < 2 {
		t.Fatalf("expected migration >= 2, got %d", v)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	w := Workspace{ID: "k", Name: "n", TemplateID: "t", TargetType: "h", TargetID: "1", TmuxSession: "gone", Status: StatusActive, CreatedAt: now, UpdatedAt: now}
	_ = st.CreateWorkspace(context.Background(), w)
	if e := st.MarkWorkspaceStaleForMissingSession(context.Background(), "k", now, "test"); e != nil {
		t.Fatal(e)
	}
	g, e2 := st.GetWorkspace(context.Background(), "k")
	if e2 != nil {
		t.Fatal(e2)
	}
	if g.Status != StatusStale || g.StaleReason == nil || *g.StaleReason != "test" {
		t.Fatalf("stale: %#v", g)
	}
}

func TestPaneBinding(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(filepath.Join(dir, "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now().UTC().Format(time.RFC3339)
	w := Workspace{ID: "w1", Name: "n", TemplateID: "t", TargetType: "h", TargetID: "g", TmuxSession: "s", Status: StatusActive, CreatedAt: now, UpdatedAt: now}
	_ = st.CreateWorkspace(context.Background(), w)
	cmd := "x"
	tt := "host"
	tid := "g"
	_, e := st.InsertPaneBinding(context.Background(), PaneBinding{
		WorkspaceID: "w1", TmuxWindowID: "0", TmuxPaneID: "%0", ToolID: "shell", TargetType: &tt, TargetID: &tid, Command: &cmd, Status: PaneStatusOK, CreatedAt: now, UpdatedAt: now,
	})
	if e != nil {
		t.Fatal(e)
	}
	pb, e2 := st.ListPaneBindingsByWorkspace(context.Background(), "w1")
	if e2 != nil || len(pb) != 1 {
		t.Fatalf("list panes: %d, %v", len(pb), e2)
	}
}
