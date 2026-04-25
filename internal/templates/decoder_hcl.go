package templates

import (
	"fmt"

	"github.com/hashicorp/hcl/v2/gohcl"
	"github.com/hashicorp/hcl/v2/hclparse"
)

type hclDecoder struct{}

func (hclDecoder) Format() SourceFormat { return FormatHCL }

// hclRoot is the top-level HCL body for a single template file (declarative blocks only).
type hclRoot struct {
	ID            string         `hcl:"id"`
	Label         string         `hcl:"label"`
	Description   string         `hcl:"description,optional"`
	Tags          []string       `hcl:"tags,optional"`
	TargetKinds   []string       `hcl:"target_kinds,optional"`
	TargetTypes   []string       `hcl:"target_types,optional"`
	Targets       []string       `hcl:"targets,optional"`
	Windows       []hclWindowBlk `hcl:"window,block"`
}

type hclWindowBlk struct {
	Name  string       `hcl:",label"`
	Focus *bool        `hcl:"focus,optional"`
	Panes []hclPaneBlk `hcl:"pane,block"`
}

type hclPaneBlk struct {
	Tool       string `hcl:"tool,optional"`
	Command    string `hcl:"command,optional"`
	TargetRef  string `hcl:"target_ref,optional"`
	Target     string `hcl:"target,optional"`
	Split      string `hcl:"split,optional"`
	Size       string `hcl:"size,optional"`
	WorkingDir string `hcl:"cwd,optional"`
}

func (hclDecoder) Decode(data []byte) (*IR, error) {
	parser := hclparse.NewParser()
	f, diags := parser.ParseHCL(data, "template.hcl")
	if diags.HasErrors() {
		return nil, fmt.Errorf("hcl: %s", diags.Error())
	}
	var out hclRoot
	diags = gohcl.DecodeBody(f.Body, nil, &out)
	if diags.HasErrors() {
		return nil, fmt.Errorf("hcl: %s", diags.Error())
	}
	if len(out.Windows) == 0 {
		return nil, fmt.Errorf("hcl: at least one `window` block is required")
	}
	ft := &fileTemplate{
		ID: out.ID, Label: out.Label, Description: out.Description,
		Tags: out.Tags, TargetKinds: out.TargetKinds, TargetTypes: out.TargetTypes, Targets: out.Targets,
	}
	for _, w := range out.Windows {
		fw := fileWindow{Name: w.Name, Focus: w.Focus, Panes: nil}
		for _, p := range w.Panes {
			fw.Panes = append(fw.Panes, filePane{
				Tool: p.Tool, Command: p.Command, TargetRef: p.TargetRef, Target: p.Target,
				Split: p.Split, Size: p.Size, WorkingDir: p.WorkingDir, Env: nil,
			})
		}
		ft.Windows = append(ft.Windows, fw)
	}
	return IRFromFileTemplate(ft)
}
