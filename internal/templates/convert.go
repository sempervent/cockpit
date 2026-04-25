package templates

import (
	"fmt"

	"github.com/joshuagrant/cockpit/pkg/models"
)

// FromWorkspaceTemplate converts a config-loaded workspace template into IR (for a single planning path).
func FromWorkspaceTemplate(t *models.WorkspaceTemplate) (*IR, error) {
	if t == nil {
		return nil, fmt.Errorf("templates: nil workspace template")
	}
	ir := &IR{
		ID:            t.ID,
		Label:         t.Label,
		Description:   t.Description,
		Tags:          append([]string(nil), t.Tags...),
		TargetKinds:   append([]string(nil), t.TargetTypes...),
		Variables:     copyStringMap(t.Variables),
		Windows:       make([]WindowIR, 0, len(t.Windows)),
		Metadata:      nil,
	}
	for _, w := range t.Windows {
		wir := WindowIR{Name: w.Name, Focus: w.Focus != nil && *w.Focus, Panes: make([]PaneIR, 0, len(w.Panes))}
		for _, p := range w.Panes {
			wir.Panes = append(wir.Panes, PaneIR{
				Tool: p.Tool, Command: p.Command, TargetRef: p.TargetRef, Target: p.Target,
				Split: p.Split, Size: p.Size, WorkingDir: p.WorkingDir, Env: copyStringMap(p.Env),
			})
		}
		ir.Windows = append(ir.Windows, wir)
	}
	if err := NormalizeIR(ir); err != nil {
		return nil, err
	}
	if err := ValidateTemplateIR(ir); err != nil {
		return nil, err
	}
	return ir, nil
}

func copyStringMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// ToPaneTemplate adapts IR pane for command rendering that still uses models.Tool lookup.
func (p PaneIR) ToPaneTemplate() models.PaneTemplate {
	return models.PaneTemplate{
		Tool: p.Tool, Command: p.Command, TargetRef: p.TargetRef, Target: p.Target,
		Split: p.Split, Size: p.Size, WorkingDir: p.WorkingDir, Env: copyStringMap(p.Env),
	}
}
