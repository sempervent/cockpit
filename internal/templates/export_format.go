package templates

import (
	"fmt"

	"github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"
)

// ExportIRAsYAML emits a normalized, importable YAML document from IR (not a byte-for-byte source reproduction).
func ExportIRAsYAML(ir *IR) ([]byte, error) {
	if ir == nil {
		return nil, fmt.Errorf("templates: nil IR")
	}
	doc := irToExportDoc(ir)
	return yaml.Marshal(doc)
}

// ExportIRAsTOML emits normalized TOML from IR (same semantics as YAML export).
func ExportIRAsTOML(ir *IR) ([]byte, error) {
	if ir == nil {
		return nil, fmt.Errorf("templates: nil IR")
	}
	doc := irToExportDoc(ir)
	var buf []byte
	buf, err := toml.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("templates: toml export: %w", err)
	}
	return buf, nil
}

// exportDoc mirrors the ingest shape so exported files re-import cleanly.
type exportDoc struct {
	ID            string            `yaml:"id" json:"id" toml:"id"`
	Label         string            `yaml:"label" json:"label" toml:"label"`
	Description   string            `yaml:"description,omitempty" json:"description,omitempty" toml:"description,omitempty"`
	Tags          []string            `yaml:"tags,omitempty" json:"tags,omitempty" toml:"tags,omitempty"`
	TargetKinds   []string            `yaml:"target_kinds,omitempty" json:"target_kinds,omitempty" toml:"target_kinds,omitempty"`
	Variables     map[string]string   `yaml:"variables,omitempty" json:"variables,omitempty" toml:"variables,omitempty"`
	Metadata      map[string]string   `yaml:"metadata,omitempty" json:"metadata,omitempty" toml:"metadata,omitempty"`
	Windows       []exportWindowDoc   `yaml:"windows" json:"windows" toml:"windows"`
}

type exportWindowDoc struct {
	Name  string           `yaml:"name" json:"name" toml:"name"`
	Focus bool             `yaml:"focus,omitempty" json:"focus,omitempty" toml:"focus,omitempty"`
	Panes []exportPaneDoc  `yaml:"panes" json:"panes" toml:"panes"`
}

type exportPaneDoc struct {
	Tool       string            `yaml:"tool,omitempty" json:"tool,omitempty" toml:"tool,omitempty"`
	Command    string            `yaml:"command,omitempty" json:"command,omitempty" toml:"command,omitempty"`
	TargetRef  string            `yaml:"target_ref,omitempty" json:"target_ref,omitempty" toml:"target_ref,omitempty"`
	Target     string            `yaml:"target,omitempty" json:"target,omitempty" toml:"target,omitempty"`
	Split      string            `yaml:"split,omitempty" json:"split,omitempty" toml:"split,omitempty"`
	Size       string            `yaml:"size,omitempty" json:"size,omitempty" toml:"size,omitempty"`
	WorkingDir string            `yaml:"cwd,omitempty" json:"cwd,omitempty" toml:"cwd,omitempty"`
	Env        map[string]string `yaml:"env,omitempty" json:"env,omitempty" toml:"env,omitempty"`
}

func irToExportDoc(ir *IR) exportDoc {
	d := exportDoc{
		ID: ir.ID, Label: ir.Label, Description: ir.Description,
		Tags: append([]string(nil), ir.Tags...),
		TargetKinds: append([]string(nil), ir.TargetKinds...),
		Variables:   copyStringMap(ir.Variables),
		Metadata:    copyStringMap(ir.Metadata),
		Windows:     nil,
	}
	for _, w := range ir.Windows {
		wd := exportWindowDoc{Name: w.Name, Focus: w.Focus, Panes: nil}
		for _, p := range w.Panes {
			wd.Panes = append(wd.Panes, exportPaneDoc{
				Tool: p.Tool, Command: p.Command, TargetRef: p.TargetRef, Target: p.Target,
				Split: p.Split, Size: p.Size, WorkingDir: p.WorkingDir, Env: copyStringMap(p.Env),
			})
		}
		d.Windows = append(d.Windows, wd)
	}
	return d
}
