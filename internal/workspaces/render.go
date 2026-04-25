package workspaces

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/joshuagrant/cockpit/internal/targets"
	"github.com/joshuagrant/cockpit/pkg/models"
)

// FindTemplate returns a workspace template by id from the bundle.
func FindTemplate(b *models.Bundle, id string) (*models.WorkspaceTemplate, error) {
	if id == "" {
		return nil, fmt.Errorf("empty template or workspace id")
	}
	for i := range b.Templates {
		if b.Templates[i].ID == id {
			return &b.Templates[i], nil
		}
	}
	return nil, fmt.Errorf("no workspace template with id %q in workspaces.yaml", id)
}

func findTool(tools []models.Tool, id string) (*models.Tool, error) {
	if id == "" {
		return nil, fmt.Errorf("empty tool id")
	}
	for i := range tools {
		if tools[i].ID == id {
			return &tools[i], nil
		}
	}
	return nil, fmt.Errorf("no tool with id %q in tools.yaml", id)
}

// renderCommandText expands one command string (tool or override) with [targets.Data] using
// the same `{{ .name }}` syntax as tools.yaml. Missing keys are errors to surface bad templates early.
func renderCommandText(cmd string, d *targets.Data) (string, error) {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return "", nil
	}
	tpl, err := template.New("c").Option("missingkey=error").Parse(cmd)
	if err != nil {
		return "", fmt.Errorf("template parse: %w", err)
	}
	var b strings.Builder
	if err := tpl.Execute(&b, d); err != nil {
		return "", fmt.Errorf("template render: %w", err)
	}
	return b.String(), nil
}

// renderPaneEnv expands each env value with [targets.Data] like pane commands. Keys whose rendered
// value is empty after trimming are dropped so operators can preset BF__* (or other) variables in
// the parent environment without a template export of "" overriding them.
func renderPaneEnv(env map[string]string, d *targets.Data) (map[string]string, error) {
	if len(env) == 0 {
		return nil, nil
	}
	out := make(map[string]string, len(env))
	for k, v := range env {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		rv, err := renderCommandText(v, d)
		if err != nil {
			return nil, fmt.Errorf("env %q: %w", k, err)
		}
		if strings.TrimSpace(rv) == "" {
			continue
		}
		out[k] = rv
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// RenderPaneCommand resolves the final shell line for a template pane: pane override, else tool from registry.
func RenderPaneCommand(b *models.Bundle, pt models.PaneTemplate, d *targets.Data) (string, error) {
	if strings.TrimSpace(pt.Command) != "" {
		// `text/template` accepts a plain shell line with no `{{` (renders to itself). With `{{` it resolves against [targets.Data].
		return renderCommandText(pt.Command, d)
	}
	tool, err := findTool(b.Tools, pt.Tool)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(tool.Command) == "" {
		return "", fmt.Errorf("tool %q has an empty command", tool.ID)
	}
	return renderCommandText(tool.Command, d)
}
