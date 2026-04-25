package templates

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/joshuagrant/cockpit/internal/state"
	"github.com/joshuagrant/cockpit/pkg/models"
)

func hexHash(n int) string { return fmt.Sprintf("%064x", n) }

func TestResolveTemplateIR_precedenceDBRowOverLogicalAndBundle(t *testing.T) {
	ctx := context.Background()
	st, err := state.Open(filepath.Join(t.TempDir(), "r.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now().UTC().Format(time.RFC3339)
	cj := `{"schema_version":1,"id":"logical-only","label":"L","target_kinds":["host"],"windows":[{"name":"m","panes":[{"tool":"shell","command":"echo db"}]}]}`
	row := state.StoredTemplate{
		ID: "dup-id", LogicalID: "logical-only", Name: "L", SourceFormat: "json", SchemaVersion: 1,
		CanonicalJSON: cj, CreatedAt: now, UpdatedAt: now, Hash: hexHash(0xA01), IsImported: true,
	}
	if _, err := st.UpsertImportedTemplate(ctx, row); err != nil {
		t.Fatal(err)
	}
	b := &models.Bundle{Templates: []models.WorkspaceTemplate{{
		ID: "dup-id", Label: "bundle", TargetTypes: []string{"host"},
		Windows: []models.WindowTemplate{{
			Name: "x",
			Panes: []models.PaneTemplate{{Tool: "shell", Command: "echo bundle"}},
		}},
	}}}
	ir, res, err := ResolveTemplateIR(ctx, st, b, "dup-id")
	if err != nil {
		t.Fatal(err)
	}
	if res.Source != ResolvedDBTemplateRow {
		t.Fatalf("want db row precedence, got %q", res.Source)
	}
	if ir.Windows[0].Panes[0].Command != "echo db" {
		t.Fatalf("expected DB canonical body, got %#v", ir.Windows[0].Panes[0])
	}
}

func TestResolveTemplateIR_logicalIdBeatsBundle(t *testing.T) {
	ctx := context.Background()
	st, err := state.Open(filepath.Join(t.TempDir(), "r2.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now().UTC().Format(time.RFC3339)
	cj := `{"schema_version":1,"id":"shared","label":"from-db","target_kinds":["host"],"windows":[{"name":"m","panes":[{"tool":"shell","command":"echo imported"}]}]}`
	row := state.StoredTemplate{
		ID: "uuid-row-1", LogicalID: "shared", Name: "from-db", SourceFormat: "json", SchemaVersion: 1,
		CanonicalJSON: cj, CreatedAt: now, UpdatedAt: now, Hash: hexHash(0xB02), IsImported: true,
	}
	if _, err := st.UpsertImportedTemplate(ctx, row); err != nil {
		t.Fatal(err)
	}
	b := &models.Bundle{Templates: []models.WorkspaceTemplate{{
		ID: "shared", Label: "bundle", TargetTypes: []string{"host"},
		Windows: []models.WindowTemplate{{
			Name: "x",
			Panes: []models.PaneTemplate{{Tool: "shell", Command: "echo bundle"}},
		}},
	}}}
	ir, res, err := ResolveTemplateIR(ctx, st, b, "shared")
	if err != nil {
		t.Fatal(err)
	}
	if res.Source != ResolvedImportedLogicalID {
		t.Fatalf("want imported logical over bundle, got %q", res.Source)
	}
	if res.DBRowID != "uuid-row-1" {
		t.Fatalf("db row: %q", res.DBRowID)
	}
	if ir.Windows[0].Panes[0].Command != "echo imported" {
		t.Fatalf("expected imported IR")
	}
}

func TestResolveTemplateIR_ambiguousLogical(t *testing.T) {
	ctx := context.Background()
	st, err := state.Open(filepath.Join(t.TempDir(), "r3.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now().UTC().Format(time.RFC3339)
	cj1 := `{"schema_version":1,"id":"dup","label":"L","target_kinds":["host"],"windows":[{"name":"m","panes":[{"tool":"shell","command":"echo one"}]}]}`
	cj2 := `{"schema_version":1,"id":"dup","label":"L","target_kinds":["host"],"windows":[{"name":"m","panes":[{"tool":"shell","command":"echo two"}]}]}`
	_, err = st.DB().ExecContext(ctx, `INSERT INTO templates (id, logical_id, name, source_format, schema_version, canonical_json, created_at, updated_at, hash, is_builtin, is_imported) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		"id-a", "dup", "L", "json", 1, cj1, now, now, hexHash(0xC01), 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.DB().ExecContext(ctx, `INSERT INTO templates (id, logical_id, name, source_format, schema_version, canonical_json, created_at, updated_at, hash, is_builtin, is_imported) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		"id-b", "dup", "L", "json", 1, cj2, now, now, hexHash(0xC02), 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = ResolveTemplateIR(ctx, st, &models.Bundle{}, "dup")
	if err == nil {
		t.Fatal("expected ambiguity error")
	}
	var amb *AmbiguousLogicalIDError
	if !errors.As(err, &amb) || amb == nil {
		t.Fatalf("expected AmbiguousLogicalIDError, got %T %v", err, err)
	}
	if len(amb.Candidates) != 2 {
		t.Fatalf("candidates: %d", len(amb.Candidates))
	}
}

func TestResolveTemplateIR_bundleFallback(t *testing.T) {
	ctx := context.Background()
	st, err := state.Open(filepath.Join(t.TempDir(), "r4.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	b := &models.Bundle{Templates: []models.WorkspaceTemplate{{
		ID: "only-yaml", Label: "Y", TargetTypes: []string{"host"},
		Windows: []models.WindowTemplate{{
			Name: "m",
			Panes: []models.PaneTemplate{{Tool: "shell", Command: "echo y"}},
		}},
	}}}
	ir, res, err := ResolveTemplateIR(ctx, st, b, "only-yaml")
	if err != nil {
		t.Fatal(err)
	}
	if res.Source != ResolvedBundleTemplate {
		t.Fatalf("got %q", res.Source)
	}
	if ir.ID != "only-yaml" {
		t.Fatalf("id %q", ir.ID)
	}
}

func TestExportYAMLRoundTripEquivalentIR(t *testing.T) {
	p := filepath.Join("..", "..", "configs", "examples", "template-ingest", "host-debug-equiv.yaml")
	ir, _, err := DecodeFile(p, "")
	if err != nil {
		t.Fatal(err)
	}
	y, err := ExportIRAsYAML(ir)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	fp := filepath.Join(dir, "x.yaml")
	if err := os.WriteFile(fp, y, 0o644); err != nil {
		t.Fatal(err)
	}
	ir2, _, err := DecodeFile(fp, "")
	if err != nil {
		t.Fatal(err)
	}
	fp1, _ := Fingerprint(ir)
	fp2, _ := Fingerprint(ir2)
	if fp1 != fp2 {
		t.Fatalf("fingerprints differ after yaml round-trip")
	}
}

func TestResolveSingleImportedLogicalID(t *testing.T) {
	ctx := context.Background()
	st, err := state.Open(filepath.Join(t.TempDir(), "r5.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now().UTC().Format(time.RFC3339)
	cj := `{"schema_version":1,"id":"mylogical","label":"T","target_kinds":["host"],"windows":[{"name":"m","panes":[{"tool":"shell","command":"echo t"}]}]}`
	row := state.StoredTemplate{
		ID: "row-1", LogicalID: "mylogical", Name: "T", SourceFormat: "json", SchemaVersion: 1,
		CanonicalJSON: cj, CreatedAt: now, UpdatedAt: now, Hash: hexHash(0xD01), IsImported: true,
	}
	if _, err := st.UpsertImportedTemplate(ctx, row); err != nil {
		t.Fatal(err)
	}
	ir, res, err := ResolveTemplateIR(ctx, st, nil, "mylogical")
	if err != nil {
		t.Fatal(err)
	}
	if res.Source != ResolvedImportedLogicalID {
		t.Fatalf("expected logical import match, got %v", res)
	}
	if ir.Windows[0].Panes[0].Command != "echo t" {
		t.Fatal("wrong ir")
	}
}
