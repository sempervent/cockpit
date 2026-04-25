package templates

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/joshuagrant/cockpit/internal/state"
)

// ImportFile decodes path, canonicalizes, and upserts into SQLite by content hash.
func ImportFile(ctx context.Context, st *state.Store, path string, formatHint string, storeRaw bool) (id, hash string, src SourceFormat, err error) {
	ir, sf, err := DecodeFile(path, formatHint)
	if err != nil {
		return "", "", "", err
	}
	cj, err := MarshalCanonicalJSON(ir)
	if err != nil {
		return "", "", "", err
	}
	fp, err := Fingerprint(ir)
	if err != nil {
		return "", "", "", err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	abspath, _ := filepath.Abs(path)
	var sp *string
	if abspath != "" {
		sp = &abspath
	}
	var raw *string
	if storeRaw {
		b, e := os.ReadFile(path)
		if e == nil {
			s := string(b)
			raw = &s
		}
	}
	row := state.StoredTemplate{
		ID:            uuid.NewString(),
		Name:          ir.Label,
		SourceFormat:  string(sf),
		SourcePath:    sp,
		SchemaVersion: ir.SchemaVersion,
		CanonicalJSON: string(cj),
		CreatedAt:     now,
		UpdatedAt:     now,
		Hash:          fp,
		IsBuiltin:     false,
		IsImported:    true,
		RawSource:     raw,
	}
	id, err = st.UpsertImportedTemplate(ctx, row)
	if err != nil {
		return "", "", "", err
	}
	return id, fp, sf, nil
}

// ValidateFile decodes and validates without persisting.
func ValidateFile(path string, formatHint string) (*IR, SourceFormat, error) {
	return DecodeFile(path, formatHint)
}

// ExportCanonicalJSON returns JSON bytes for a stored template (optionally indented for humans).
func ExportCanonicalJSON(ctx context.Context, st *state.Store, id string, indent bool) ([]byte, error) {
	row, err := st.GetTemplate(ctx, id)
	if err != nil {
		return nil, err
	}
	if !indent {
		return []byte(row.CanonicalJSON), nil
	}
	var v any
	if err := json.Unmarshal([]byte(row.CanonicalJSON), &v); err != nil {
		return nil, fmt.Errorf("templates: export: %w", err)
	}
	return json.MarshalIndent(v, "", "  ")
}
