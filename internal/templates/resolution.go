package templates

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/joshuagrant/cockpit/internal/state"
	"github.com/joshuagrant/cockpit/pkg/models"
)

// ResolutionSource identifies how a template reference was resolved (precedence among non-workspace tiers).
type ResolutionSource string

const (
	// ResolvedDBTemplateRow is SQLite templates.id (primary key).
	ResolvedDBTemplateRow ResolutionSource = "db_template_row"
	// ResolvedImportedLogicalID is a unique logical IR id among imported rows.
	ResolvedImportedLogicalID ResolutionSource = "imported_logical_id"
	// ResolvedBundleTemplate is workspaces.yaml template id.
	ResolvedBundleTemplate ResolutionSource = "bundle_template"
)

// Resolution describes how a reference string mapped to a template IR.
type Resolution struct {
	Source           ResolutionSource
	DBRowID          string
	LogicalID        string
	BundleTemplateID string
}

// OperatorLine is a short human-readable line for CLI output (precedence documentation lives in README).
func (r Resolution) OperatorLine() string {
	switch r.Source {
	case ResolvedDBTemplateRow:
		return fmt.Sprintf("Resolved: SQLite template row id %q (logical template id %q).", r.DBRowID, r.LogicalID)
	case ResolvedImportedLogicalID:
		return fmt.Sprintf("Resolved: imported template by logical id %q (SQLite row id %q).", r.LogicalID, r.DBRowID)
	case ResolvedBundleTemplate:
		return fmt.Sprintf("Resolved: config bundle template id %q (workspaces.yaml).", r.BundleTemplateID)
	default:
		return "Resolved: (unknown)"
	}
}

// AmbiguousLogicalIDError is returned when multiple imported rows share the same logical IR id.
type AmbiguousLogicalIDError struct {
	LogicalID  string
	Candidates []state.StoredTemplate
}

func (e *AmbiguousLogicalIDError) Error() string {
	var b strings.Builder
	_, _ = fmt.Fprintf(&b, "templates: ambiguous logical template id %q matches %d imported rows; use a SQLite row id instead:\n", e.LogicalID, len(e.Candidates))
	for _, c := range e.Candidates {
		_, _ = fmt.Fprintf(&b, "  - row id %q  label=%q  hash=%s  updated=%s\n", c.ID, c.Name, shortHash(c.Hash), c.UpdatedAt)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func shortHash(h string) string {
	if len(h) > 16 {
		return h[:16] + "…"
	}
	return h
}

// ResolveTemplateIR resolves a template reference with precedence:
//  1) SQLite templates.id (row primary key)
//  2) logical IR id among imported rows (exactly one row, else ambiguity error)
//  3) config bundle template id (workspaces.yaml)
//
// Persisted workspace id is handled in [workspaces.Service.OpenByName] before calling this function.
func ResolveTemplateIR(ctx context.Context, st *state.Store, b *models.Bundle, ref string) (*IR, Resolution, error) {
	row, ir, res, err := ResolveTemplateReference(ctx, st, b, ref)
	if err != nil {
		return nil, Resolution{}, err
	}
	_ = row
	return ir, res, nil
}

// ResolveTemplateReference resolves ref to optional DB row + IR + resolution metadata.
// When the match is bundle-only, row is nil and ir is non-nil.
func ResolveTemplateReference(ctx context.Context, st *state.Store, b *models.Bundle, ref string) (*state.StoredTemplate, *IR, Resolution, error) {
	if strings.TrimSpace(ref) == "" {
		return nil, nil, Resolution{}, fmt.Errorf("templates: empty template reference")
	}
	if st != nil {
		if row, err := st.GetTemplate(ctx, ref); err == nil {
			ir, err2 := irFromStoredRow(row)
			if err2 != nil {
				return nil, nil, Resolution{}, err2
			}
			lid := row.LogicalID
			if lid == "" {
				lid = ir.ID
			}
			return &row, ir, Resolution{Source: ResolvedDBTemplateRow, DBRowID: row.ID, LogicalID: lid}, nil
		} else if !errors.Is(err, state.ErrNotFound) {
			return nil, nil, Resolution{}, err
		}
		rows, err := st.ListTemplatesByLogicalID(ctx, ref)
		if err != nil {
			return nil, nil, Resolution{}, err
		}
		switch len(rows) {
		case 0:
			// fall through
		case 1:
			row := rows[0]
			ir, err2 := irFromStoredRow(row)
			if err2 != nil {
				return nil, nil, Resolution{}, err2
			}
			lid := row.LogicalID
			if lid == "" {
				lid = ir.ID
			}
			return &row, ir, Resolution{Source: ResolvedImportedLogicalID, DBRowID: row.ID, LogicalID: lid}, nil
		default:
			return nil, nil, Resolution{}, &AmbiguousLogicalIDError{LogicalID: ref, Candidates: rows}
		}
	}
	if b != nil {
		for i := range b.Templates {
			if b.Templates[i].ID == ref {
				ir, err := FromWorkspaceTemplate(&b.Templates[i])
				if err != nil {
					return nil, nil, Resolution{}, err
				}
				return nil, ir, Resolution{Source: ResolvedBundleTemplate, LogicalID: ir.ID, BundleTemplateID: ref}, nil
			}
		}
	}
	return nil, nil, Resolution{}, fmt.Errorf("templates: no template %q (not a DB row id, unique logical id, or bundle template id)", ref)
}

func irFromStoredRow(row state.StoredTemplate) (*IR, error) {
	ir, err := UnmarshalCanonicalJSON([]byte(row.CanonicalJSON))
	if err != nil {
		return nil, err
	}
	if err := ValidateTemplateIR(ir); err != nil {
		return nil, err
	}
	return ir, nil
}

// ResolveIR loads a template by reference using [ResolveTemplateIR] and discards resolution metadata.
func ResolveIR(ctx context.Context, st *state.Store, b *models.Bundle, ref string) (*IR, error) {
	ir, _, err := ResolveTemplateIR(ctx, st, b, ref)
	return ir, err
}
