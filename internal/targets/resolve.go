// Package targets resolves [models.Host], [models.Cluster], and [models.Project] from config
// for workspace launch. Service targets (systemd) are not implemented here.
package targets

import (
	"fmt"
	"strings"

	"github.com/joshuagrant/cockpit/pkg/models"
)

// Kind identifies which registry entry was resolved.
type Kind string

const (
	Host    Kind = "host"
	Cluster Kind = "cluster"
	Project Kind = "project"
)

// Ref is a resolved, typed target the workspace layer can render against.
type Ref struct {
	Kind    Kind
	ID      string
	Label   string
	Host    *models.Host
	Cluster *models.Cluster
	Project *models.Project
}

// Data carries pointer fields for text/template; names match config examples (e.g. .Host, .Cluster, .Target).
type Data struct {
	Host    *models.Host
	Cluster *models.Cluster
	Project *models.Project
	Target  TargetTmpl
	Shell   string
}

// TargetTmpl is a small shape used in tools.yaml like "ssh {{ .Target.SSH }}".
type TargetTmpl struct {
	Kind  string
	ID    string
	Label string
	SSH   string
	// KubeContext for cluster; named to match k9s and kubectl templates.
	KubeContext string
	Path        string
}

// NewData builds a [Data] from a [Ref] and the shell path to embed in [Data.Shell].
func NewData(r Ref, shell string) *Data {
	d := &Data{Shell: strings.TrimSpace(shell)}
	if r.Host != nil {
		d.Host = r.Host
		tt := TargetTmpl{Kind: string(Host), ID: r.Host.ID, Label: r.Host.Label, SSH: r.Host.SSH}
		if tt.Label == "" {
			tt.Label = r.Host.ID
		}
		d.Target = tt
	} else if r.Cluster != nil {
		d.Cluster = r.Cluster
		tt := TargetTmpl{Kind: string(Cluster), ID: r.Cluster.ID, Label: r.Cluster.Label, KubeContext: r.Cluster.KubeContext}
		if tt.Label == "" {
			tt.Label = r.Cluster.ID
		}
		d.Target = tt
	} else if r.Project != nil {
		d.Project = r.Project
		tt := TargetTmpl{Kind: string(Project), ID: r.Project.ID, Label: r.Project.Label, Path: r.Project.Path}
		if tt.Label == "" {
			tt.Label = r.Project.ID
		}
		d.Target = tt
	} else {
		// r must point to one of them
		d.Target = TargetTmpl{ID: r.ID, Label: r.Label}
	}
	return d
}

// FromBundle returns a [Ref] for a stored kind/id against registries in [Bundle].
func FromBundle(b models.Bundle, k Kind, id string) (Ref, error) {
	if strings.TrimSpace(id) == "" {
		return Ref{}, fmt.Errorf("target id is required")
	}
	switch k {
	case Host:
		for _, h := range b.Hosts {
			if h.ID == id {
				cp := h
				return Ref{Kind: k, ID: h.ID, Label: h.Label, Host: &cp}, nil
			}
		}
		return Ref{}, fmt.Errorf("no host with id %q in hosts.yaml", id)
	case Cluster:
		for _, c := range b.Clusters {
			if c.ID == id {
				cp := c
				return Ref{Kind: k, ID: c.ID, Label: c.Label, Cluster: &cp}, nil
			}
		}
		return Ref{}, fmt.Errorf("no cluster with id %q in clusters.yaml", id)
	case Project:
		for _, p := range b.Projects {
			if p.ID == id {
				cp := p
				return Ref{Kind: k, ID: p.ID, Label: p.Label, Project: &cp}, nil
			}
		}
		return Ref{}, fmt.Errorf("no project with id %q in projects.yaml", id)
	default:
		return Ref{}, fmt.Errorf("unknown target kind %q (supported: host, cluster, project)", k)
	}
}

// InferKind from a single [models.WorkspaceTemplate].TargetTypes list.
// If the template lists exactly one type, that type is used; otherwise the caller must pass it explicitly.
func InferKind(t models.WorkspaceTemplate) (Kind, error) {
	return InferTargetKinds(t.TargetTypes, t.ID)
}

// InferTargetKinds infers a single [Kind] when kinds contains exactly one entry (normalized names).
func InferTargetKinds(kinds []string, templateID string) (Kind, error) {
	if len(kinds) == 0 {
		ref := templateID
		if ref == "" {
			ref = "(template)"
		}
		return "", fmt.Errorf("template %q has no target kinds: cannot infer", ref)
	}
	if len(kinds) == 1 {
		return ParseKind(kinds[0])
	}
	ref := templateID
	if ref == "" {
		ref = "(template)"
	}
	return "", fmt.Errorf("template %q has multiple target kinds: choose one with --target-type", ref)
}

// ParseKind maps strings from YAML to [Kind].
func ParseKind(s string) (Kind, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "host":
		return Host, nil
	case "cluster", "k8s", "kubernetes":
		return Cluster, nil
	case "project", "repo":
		return Project, nil
	default:
		return "", fmt.Errorf("unknown target type %q", s)
	}
}
