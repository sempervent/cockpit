// Package config loads and validates blackframe YAML configuration from a directory.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/joshuagrant/cockpit/pkg/models"
)

// LoadDir reads all YAML config files from dir, merges them into a [models.Bundle], and
// applies reasonable defaults. Call [Validate] before use.
func LoadDir(dir string) (models.Bundle, error) {
	dir = filepath.Clean(dir)
	if dir == "" {
		return models.Bundle{}, fmt.Errorf("config directory is empty")
	}
	st, err := os.Stat(dir)
	if err != nil {
		return models.Bundle{}, fmt.Errorf("config dir: %w", err)
	}
	if !st.IsDir() {
		return models.Bundle{}, fmt.Errorf("config path is not a directory: %s", dir)
	}

	cpath := filepath.Join(dir, "config.yaml")
	cdata, err := os.ReadFile(cpath)
	if err != nil {
		if os.IsNotExist(err) {
			return models.Bundle{}, fmt.Errorf("config.yaml: not found in %q (required)", dir)
		}
		return models.Bundle{}, fmt.Errorf("config.yaml: %w", err)
	}
	var g models.Global
	if err := yaml.Unmarshal(cdata, &g); err != nil {
		return models.Bundle{}, fmt.Errorf("config.yaml: yaml: %w", err)
	}
	g = applyGlobalDefaults(g)

	hosts, err := readHostsFile(dir)
	if err != nil {
		return models.Bundle{}, err
	}
	clusters, err := readClustersFile(dir)
	if err != nil {
		return models.Bundle{}, err
	}
	projects, err := readProjectsFile(dir)
	if err != nil {
		return models.Bundle{}, err
	}
	tools, err := readToolsFile(dir)
	if err != nil {
		return models.Bundle{}, err
	}
	templates, err := readWorkspaceTemplatesFile(dir)
	if err != nil {
		return models.Bundle{}, err
	}

	return models.Bundle{
		ConfigDir: dir,
		Global:    g,
		Hosts:     hosts,
		Clusters:  clusters,
		Projects:  projects,
		Tools:     tools,
		Templates: templates,
	}, nil
}

type hostsRoot struct {
	Hosts []models.Host `yaml:"hosts"`
}

type clustersRoot struct {
	Clusters []models.Cluster `yaml:"clusters"`
}

type projectsRoot struct {
	Projects []models.Project `yaml:"projects"`
}

type toolsRoot struct {
	Tools []models.Tool `yaml:"tools"`
}

type workspaceFileRaw struct {
	Templates []workspaceTemplateRaw `yaml:"templates"`
}

type workspaceTemplateRaw struct {
	ID          string   `yaml:"id"`
	Label       string   `yaml:"label"`
	Description string   `yaml:"description"`
	Tags        []string `yaml:"tags"`
	TargetTypes []string `yaml:"target_types"`
	Targets     []string `yaml:"targets"`
	Windows     []models.WindowTemplate `yaml:"windows"`
	Variables   map[string]string         `yaml:"variables"`
}

func readHostsFile(dir string) ([]models.Host, error) {
	path := filepath.Join(dir, "hosts.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("hosts.yaml: %w", err)
	}
	var root hostsRoot
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("hosts.yaml: yaml: %w", err)
	}
	return root.Hosts, nil
}

func readClustersFile(dir string) ([]models.Cluster, error) {
	path := filepath.Join(dir, "clusters.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("clusters.yaml: %w", err)
	}
	var root clustersRoot
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("clusters.yaml: yaml: %w", err)
	}
	return root.Clusters, nil
}

func readProjectsFile(dir string) ([]models.Project, error) {
	path := filepath.Join(dir, "projects.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("projects.yaml: %w", err)
	}
	var root projectsRoot
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("projects.yaml: yaml: %w", err)
	}
	return root.Projects, nil
}

func readToolsFile(dir string) ([]models.Tool, error) {
	path := filepath.Join(dir, "tools.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("tools.yaml: %w", err)
	}
	var root toolsRoot
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("tools.yaml: yaml: %w", err)
	}
	return root.Tools, nil
}

func readWorkspaceTemplatesFile(dir string) ([]models.WorkspaceTemplate, error) {
	path := filepath.Join(dir, "workspaces.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("workspaces.yaml: %w", err)
	}
	var root workspaceFileRaw
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("workspaces.yaml: yaml: %w", err)
	}
	out := make([]models.WorkspaceTemplate, 0, len(root.Templates))
	for _, t := range root.Templates {
		wt := models.WorkspaceTemplate{
			ID:          t.ID,
			Label:       t.Label,
			Description: t.Description,
			Tags:        t.Tags,
			TargetTypes: mergeTargetTypes(t.TargetTypes, t.Targets),
			Windows:     t.Windows,
			Variables: t.Variables,
		}
		out = append(out, wt)
	}
	return out, nil
}

func mergeTargetTypes(a, b []string) []string {
	seen := make(map[string]struct{})
	for _, s := range append(append([]string{}, a...), b...) {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

func applyGlobalDefaults(g models.Global) models.Global {
	if strings.TrimSpace(g.App.DefaultShell) == "" {
		g.App.DefaultShell = "/bin/bash"
	}
	if g.Tmux.SessionPrefix == "" {
		g.Tmux.SessionPrefix = "blackframe"
	}
	if g.Keys.Palette == "" {
		g.Keys.Palette = ":"
	}
	if g.Keys.Search == "" {
		g.Keys.Search = "/"
	}
	if g.Keys.Help == "" {
		g.Keys.Help = "?"
	}
	if g.UI.Theme == "" {
		g.UI.Theme = "auto"
	}
	if g.UI.ConfirmDestructiveActions == nil {
		t := true
		g.UI.ConfirmDestructiveActions = &t
	}
	if g.UI.ShowIcons == nil {
		t := true
		g.UI.ShowIcons = &t
	}
	if g.Tmux.PreferCurrentClient == nil {
		t := true
		g.Tmux.PreferCurrentClient = &t
	}
	if g.Tmux.CreateDetachedByDefault == nil {
		f := false
		g.Tmux.CreateDetachedByDefault = &f
	}
	return g
}
