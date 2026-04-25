package templates

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/joshuagrant/cockpit/internal/state"
)

func TestDecodeFormatsHostDebugEquiv(t *testing.T) {
	dir := filepath.Join("..", "..", "configs", "examples", "template-ingest")
	paths := map[string]string{
		"yaml": filepath.Join(dir, "host-debug-equiv.yaml"),
		"json": filepath.Join(dir, "host-debug-equiv.json"),
		"toml": filepath.Join(dir, "host-debug-equiv.toml"),
		"hcl":  filepath.Join(dir, "host-debug-equiv.hcl"),
	}
	var fp string
	for name, p := range paths {
		t.Run(name, func(t *testing.T) {
			ir, sf, err := DecodeFile(p, "")
			if err != nil {
				t.Fatal(err)
			}
			if sf != SourceFormat(name) {
				t.Fatalf("format: got %s want %s", sf, name)
			}
			got, err := Fingerprint(ir)
			if err != nil {
				t.Fatal(err)
			}
			if fp == "" {
				fp = got
			} else if got != fp {
				t.Fatalf("fingerprint mismatch for %s: %s vs baseline %s", name, got, fp)
			}
		})
	}
}

func TestCanonicalRoundTrip(t *testing.T) {
	p := filepath.Join("..", "..", "configs", "examples", "template-ingest", "host-debug-equiv.yaml")
	ir, _, err := DecodeFile(p, "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := MarshalCanonicalJSON(ir)
	if err != nil {
		t.Fatal(err)
	}
	ir2, err := UnmarshalCanonicalJSON(b)
	if err != nil {
		t.Fatal(err)
	}
	fp1, _ := Fingerprint(ir)
	fp2, _ := Fingerprint(ir2)
	if fp1 != fp2 {
		t.Fatalf("round-trip fingerprint drift: %s vs %s", fp1, fp2)
	}
}

func TestImportAndReloadFromDB(t *testing.T) {
	st, err := state.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	p := filepath.Join("..", "..", "configs", "examples", "template-ingest", "host-debug-equiv.json")
	id, hash, sf, lid, err := ImportFile(context.Background(), st, p, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if id == "" || hash == "" || sf != FormatJSON || lid != "host-debug-equiv" {
		t.Fatalf("bad import: id=%q hash=%q sf=%s lid=%q", id, hash, sf, lid)
	}
	row, err := st.GetTemplate(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	ir, err := UnmarshalCanonicalJSON([]byte(row.CanonicalJSON))
	if err != nil {
		t.Fatal(err)
	}
	if ir.ID != "host-debug-equiv" {
		t.Fatalf("id: %q", ir.ID)
	}
	// second import same file returns same id (hash upsert)
	id2, _, _, _, err := ImportFile(context.Background(), st, p, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if id2 != id {
		t.Fatalf("expected same id on re-import, got %s vs %s", id2, id)
	}
}
