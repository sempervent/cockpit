package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/joshuagrant/cockpit/pkg/models"
)

// Validate performs cross-reference and semantic checks on a loaded [models.Bundle] and
// returns a single error aggregating all problems.
func Validate(b models.Bundle) error {
	var errs []error

	seenHost := make(map[string]int)
	for _, h := range b.Hosts {
		seenHost[strings.TrimSpace(h.ID)]++
	}
	for id, n := range seenHost {
		if id == "" || n <= 1 {
			continue
		}
		errs = append(errs, fmt.Errorf("duplicate host id %q (%d times)", id, n))
	}

	seenCluster := make(map[string]int)
	for _, c := range b.Clusters {
		seenCluster[strings.TrimSpace(c.ID)]++
	}
	for id, n := range seenCluster {
		if id == "" || n <= 1 {
			continue
		}
		errs = append(errs, fmt.Errorf("duplicate cluster id %q (%d times)", id, n))
	}

	seenProject := make(map[string]int)
	for _, p := range b.Projects {
		seenProject[strings.TrimSpace(p.ID)]++
	}
	for id, n := range seenProject {
		if id == "" || n <= 1 {
			continue
		}
		errs = append(errs, fmt.Errorf("duplicate project id %q (%d times)", id, n))
	}

	seenTool := make(map[string]int)
	for _, t := range b.Tools {
		seenTool[strings.TrimSpace(t.ID)]++
	}
	for id, n := range seenTool {
		if id == "" || n <= 1 {
			continue
		}
		errs = append(errs, fmt.Errorf("duplicate tool id %q (%d times)", id, n))
	}

	seenTmpl := make(map[string]int)
	for _, w := range b.Templates {
		seenTmpl[strings.TrimSpace(w.ID)]++
	}
	for id, n := range seenTmpl {
		if id == "" || n <= 1 {
			continue
		}
		errs = append(errs, fmt.Errorf("duplicate workspace template id %q (%d times)", id, n))
	}

	toolSet := make(map[string]struct{})
	for _, t := range b.Tools {
		tt := strings.TrimSpace(t.ID)
		if tt == "" {
			errs = append(errs, errors.New("tools: entry with empty id"))
			continue
		}
		toolSet[tt] = struct{}{}
		if strings.TrimSpace(t.Command) == "" {
			errs = append(errs, fmt.Errorf("tool %q: command is required", tt))
		}
	}

	for _, h := range b.Hosts {
		id := strings.TrimSpace(h.ID)
		if id == "" {
			errs = append(errs, errors.New("hosts: entry with empty id"))
		} else {
			if strings.TrimSpace(h.SSH) == "" {
				errs = append(errs, fmt.Errorf("host %q: ssh is required", id))
			}
		}
	}
	for _, c := range b.Clusters {
		if strings.TrimSpace(c.ID) == "" {
			errs = append(errs, errors.New("clusters: entry with empty id"))
		} else if strings.TrimSpace(c.KubeContext) == "" {
			errs = append(errs, fmt.Errorf("cluster %q: kube_context is required", c.ID))
		}
	}
	for _, p := range b.Projects {
		if strings.TrimSpace(p.ID) == "" {
			errs = append(errs, errors.New("projects: entry with empty id"))
		} else if strings.TrimSpace(p.Path) == "" {
			errs = append(errs, fmt.Errorf("project %q: path is required", p.ID))
		}
	}

	for i, w := range b.Templates {
		prefix := fmt.Sprintf("template %d", i+1)
		if strings.TrimSpace(w.ID) == "" {
			errs = append(errs, fmt.Errorf("workspace template %s: id is required", prefix))
		} else {
			prefix = w.ID
		}
		if len(w.Windows) == 0 {
			errs = append(errs, fmt.Errorf("template %q: at least one window is required", prefix))
			continue
		}
		for j, win := range w.Windows {
			wp := fmt.Sprintf("template %q window %d", prefix, j+1)
			if strings.TrimSpace(win.Name) == "" {
				errs = append(errs, fmt.Errorf("%s: name is required", wp))
			}
			if len(win.Panes) == 0 {
				errs = append(errs, fmt.Errorf("%s: at least one pane is required", wp))
			}
			for k, pane := range win.Panes {
				pp := fmt.Sprintf("%s pane %d", wp, k+1)
				tid := strings.TrimSpace(pane.Tool)
				if tid == "" {
					errs = append(errs, fmt.Errorf("%s: tool is required", pp))
					continue
				}
				if _, ok := toolSet[tid]; !ok {
					errs = append(errs, fmt.Errorf("%s: unknown tool %q (not in tools.yaml)", pp, tid))
				}
			}
		}
	}

	if len(errs) == 0 {
		return nil
	}
	if len(errs) == 1 {
		return fmt.Errorf("config validation: %w", errs[0])
	}
	return fmt.Errorf("config validation: %d issues:\n%w", len(errs), errors.Join(errs...))
}
