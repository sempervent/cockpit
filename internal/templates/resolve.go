package templates

import (
	"context"
	"errors"
	"fmt"

	"github.com/joshuagrant/cockpit/internal/state"
	"github.com/joshuagrant/cockpit/pkg/models"
)

// ResolveIR loads a template by id from SQLite (canonical JSON) first, then from config bundle.
func ResolveIR(ctx context.Context, st *state.Store, b *models.Bundle, id string) (*IR, error) {
	if id == "" {
		return nil, fmt.Errorf("templates: empty id")
	}
	if st != nil {
		row, err := st.GetTemplate(ctx, id)
		if err == nil {
			ir, err2 := UnmarshalCanonicalJSON([]byte(row.CanonicalJSON))
			if err2 != nil {
				return nil, err2
			}
			if err := ValidateTemplateIR(ir); err != nil {
				return nil, err
			}
			return ir, nil
		}
		if !errors.Is(err, state.ErrNotFound) {
			return nil, err
		}
	}
	if b != nil {
		for i := range b.Templates {
			if b.Templates[i].ID == id {
				return FromWorkspaceTemplate(&b.Templates[i])
			}
		}
	}
	return nil, fmt.Errorf("templates: no template %q in database or workspaces.yaml", id)
}
