package templates

import (
	"fmt"
	"strings"
)

// ValidateTemplateIR checks IR invariants after normalization.
func ValidateTemplateIR(ir *IR) error {
	if ir == nil {
		return fmt.Errorf("templates: nil IR")
	}
	if ir.ID == "" {
		return fmt.Errorf("template id is required")
	}
	if ir.Label == "" {
		return fmt.Errorf("template %q: label is required", ir.ID)
	}
	if len(ir.TargetKinds) == 0 {
		return fmt.Errorf("template %q: at least one target kind is required", ir.ID)
	}
	for _, k := range ir.TargetKinds {
		switch k {
		case "host", "cluster", "project":
		default:
			return fmt.Errorf("template %q: unsupported target kind %q (supported: host, cluster, project)", ir.ID, k)
		}
	}
	if len(ir.Windows) == 0 {
		return fmt.Errorf("template %q: at least one window is required", ir.ID)
	}
	for wi, w := range ir.Windows {
		if w.Name == "" {
			return fmt.Errorf("template %q: window %d: name is required", ir.ID, wi)
		}
		if len(w.Panes) == 0 {
			return fmt.Errorf("template %q: window %q: at least one pane is required", ir.ID, w.Name)
		}
		for pi, p := range w.Panes {
			if strings.TrimSpace(p.Tool) == "" && strings.TrimSpace(p.Command) == "" {
				return fmt.Errorf("template %q: window %q pane %d: tool or command is required", ir.ID, w.Name, pi)
			}
		}
	}
	return nil
}
