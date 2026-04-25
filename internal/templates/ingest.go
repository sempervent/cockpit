package templates

import (
	"fmt"
	"slices"
	"strings"
)

// fileWindow is the ingest shape for a window (format-specific decoders fill this).
type fileWindow struct {
	Name   string      `json:"name" yaml:"name" toml:"name"`
	Focus  *bool       `json:"focus,omitempty" yaml:"focus,omitempty" toml:"focus,omitempty"`
	Panes  []filePane  `json:"panes" yaml:"panes" toml:"panes"`
}

// filePane is the ingest shape for a pane.
type filePane struct {
	Tool       string            `json:"tool" yaml:"tool" toml:"tool"`
	Command    string            `json:"command,omitempty" yaml:"command,omitempty" toml:"command,omitempty"`
	TargetRef  string            `json:"target_ref,omitempty" yaml:"target_ref,omitempty" toml:"target_ref,omitempty"`
	Target     string            `json:"target,omitempty" yaml:"target,omitempty" toml:"target,omitempty"`
	Split      string            `json:"split,omitempty" yaml:"split,omitempty" toml:"split,omitempty"`
	Size       string            `json:"size,omitempty" yaml:"size,omitempty" toml:"size,omitempty"`
	WorkingDir string            `json:"cwd,omitempty" yaml:"cwd,omitempty" toml:"cwd,omitempty"`
	Env        map[string]string `json:"env,omitempty" yaml:"env,omitempty" toml:"env,omitempty"`
}

// fileTemplate is the shared ingest document body (after decoder strips format quirks).
type fileTemplate struct {
	ID            string            `json:"id" yaml:"id" toml:"id"`
	Label         string            `json:"label" yaml:"label" toml:"label"`
	Description   string            `json:"description,omitempty" yaml:"description,omitempty" toml:"description,omitempty"`
	Tags          []string          `json:"tags,omitempty" yaml:"tags,omitempty" toml:"tags,omitempty"`
	TargetKinds   []string          `json:"target_kinds,omitempty" yaml:"target_kinds,omitempty" toml:"target_kinds,omitempty"`
	TargetTypes   []string          `json:"target_types,omitempty" yaml:"target_types,omitempty" toml:"target_types,omitempty"`
	Targets       []string          `json:"targets,omitempty" yaml:"targets,omitempty" toml:"targets,omitempty"`
	Variables     map[string]string `json:"variables,omitempty" yaml:"variables,omitempty" toml:"variables,omitempty"`
	Windows       []fileWindow      `json:"windows" yaml:"windows" toml:"windows"`
	Metadata      map[string]string `json:"metadata,omitempty" yaml:"metadata,omitempty" toml:"metadata,omitempty"`
}

// fileRootOptional supports wrapped multi-template YAML style.
type fileRootOptional struct {
	Templates []fileTemplate `json:"templates" yaml:"templates" toml:"templates"`
	Template  *fileTemplate  `json:"template,omitempty" yaml:"template,omitempty" toml:"template,omitempty"`
}

// IRFromFileTemplate merges aliases, normalizes, and validates.
func IRFromFileTemplate(ft *fileTemplate) (*IR, error) {
	if ft == nil {
		return nil, fmt.Errorf("templates: nil file template")
	}
	tk := mergeTargetTypeFields(ft.TargetKinds, ft.TargetTypes, ft.Targets)
	ir := &IR{
		ID: ft.ID, Label: ft.Label, Description: ft.Description,
		Tags: ft.Tags, TargetKinds: tk, Variables: ft.Variables, Metadata: ft.Metadata,
		Windows: make([]WindowIR, 0, len(ft.Windows)),
	}
	for _, w := range ft.Windows {
		wir := WindowIR{Name: w.Name, Focus: w.Focus != nil && *w.Focus, Panes: make([]PaneIR, 0, len(w.Panes))}
		for _, p := range w.Panes {
			wir.Panes = append(wir.Panes, PaneIR{
				Tool: p.Tool, Command: p.Command, TargetRef: p.TargetRef, Target: p.Target,
				Split: p.Split, Size: p.Size, WorkingDir: p.WorkingDir, Env: p.Env,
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

// PickFileTemplate unwraps optional root shapes; returns exactly one template or an error.
func PickFileTemplate(root fileRootOptional, inline *fileTemplate) (*fileTemplate, error) {
	if inline != nil && (len(root.Templates) > 0 || root.Template != nil) {
		return nil, fmt.Errorf("templates: ambiguous file: both inline template and wrapper fields are set")
	}
	if inline != nil {
		return inline, nil
	}
	if root.Template != nil && len(root.Templates) > 0 {
		return nil, fmt.Errorf("templates: provide either `template` or `templates`, not both")
	}
	if root.Template != nil {
		return root.Template, nil
	}
	if len(root.Templates) == 1 {
		t := root.Templates[0]
		return &t, nil
	}
	if len(root.Templates) > 1 {
		return nil, fmt.Errorf("templates: file contains %d templates; import one template per file in this phase", len(root.Templates))
	}
	return nil, fmt.Errorf("templates: no template found in file (expected top-level id/label/windows or a `template` / single-element `templates` block)")
}

func mergeTargetTypeFields(a, b, c []string) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, s := range slices.Concat(a, b, c) {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	return out
}
