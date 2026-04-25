package templates

import (
	"fmt"
	"slices"
	"strings"
)

// NormalizeIR applies interchange rules: sorted/deduped tags and target kinds, canonical splits, trimmed strings.
func NormalizeIR(ir *IR) error {
	if ir == nil {
		return fmt.Errorf("templates: nil IR")
	}
	ir.SchemaVersion = SchemaVersion
	ir.ID = strings.TrimSpace(ir.ID)
	ir.Label = strings.TrimSpace(ir.Label)
	ir.Description = strings.TrimSpace(ir.Description)
	ir.Tags = normalizeStringSlice(ir.Tags)
	ir.TargetKinds = normalizeTargetKinds(ir.TargetKinds)
	if ir.Variables != nil {
		out := make(map[string]string, len(ir.Variables))
		for k, v := range ir.Variables {
			k = strings.TrimSpace(k)
			if k == "" {
				continue
			}
			out[k] = strings.TrimSpace(v)
		}
		ir.Variables = out
	}
	if ir.Metadata != nil {
		out := make(map[string]string, len(ir.Metadata))
		for k, v := range ir.Metadata {
			k = strings.TrimSpace(k)
			if k == "" {
				continue
			}
			out[k] = strings.TrimSpace(v)
		}
		ir.Metadata = out
	}
	for wi := range ir.Windows {
		w := &ir.Windows[wi]
		w.Name = strings.TrimSpace(w.Name)
		for pi := range w.Panes {
			p := &w.Panes[pi]
			p.Tool = strings.TrimSpace(p.Tool)
			p.Command = strings.TrimSpace(p.Command)
			p.TargetRef = strings.TrimSpace(p.TargetRef)
			p.Target = strings.TrimSpace(p.Target)
			p.Size = strings.TrimSpace(p.Size)
			p.WorkingDir = strings.TrimSpace(p.WorkingDir)
			s, err := normalizeSplitKeyword(p.Split, pi == 0)
			if err != nil {
				return fmt.Errorf("window %q pane %d: %w", w.Name, pi, err)
			}
			p.Split = s
			if p.Env != nil {
				em := make(map[string]string, len(p.Env))
				for ek, ev := range p.Env {
					ek = strings.TrimSpace(ek)
					if ek == "" {
						continue
					}
					em[ek] = strings.TrimSpace(ev)
				}
				p.Env = em
			}
		}
	}
	return nil
}

func normalizeStringSlice(in []string) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

func normalizeTargetKinds(in []string) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, s := range in {
		s = strings.ToLower(strings.TrimSpace(s))
		switch s {
		case "k8s", "kubernetes":
			s = "cluster"
		case "repo":
			s = "project"
		case "":
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// normalizeSplitKeyword returns canonical split name for storage; first pane must be empty.
func normalizeSplitKeyword(raw string, isFirst bool) (string, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if isFirst {
		if s == "" {
			return "", nil
		}
		return "", fmt.Errorf("first pane must not set split (got %q)", raw)
	}
	if s == "" {
		return "bottom", nil
	}
	switch s {
	case "right", "h", "horizontal":
		return "right", nil
	case "bottom", "down", "v", "vertical":
		return "bottom", nil
	case "left", "top", "up":
		return "", fmt.Errorf("split %q is not supported (supported: right, bottom)", raw)
	default:
		return "", fmt.Errorf("unknown split %q", raw)
	}
}
