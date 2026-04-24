// Package health aggregates high-level health checks (config, tmux, state path, optional consistency).
package health

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joshuagrant/cockpit/internal/config"
	"github.com/joshuagrant/cockpit/internal/inspect"
	"github.com/joshuagrant/cockpit/internal/state"
	"github.com/joshuagrant/cockpit/internal/tmux"
	"github.com/joshuagrant/cockpit/pkg/models"
)

// Check is a single line result for [Report.String].
type Check struct {
	OK   bool
	Name string
	Note string
}

// Report is a set of [Check] entries and optional messages.
type Report struct {
	Checks []Check
	Errors []error
}

// String is a concise, human-readable summary.
func (r *Report) String() string {
	var b strings.Builder
	if len(r.Errors) > 0 {
		b.WriteString("issues:\n")
		for _, e := range r.Errors {
			b.WriteString("  - ")
			b.WriteString(e.Error())
			b.WriteRune('\n')
		}
	}
	if len(r.Checks) == 0 {
		if b.Len() == 0 {
			return "no checks (internal error)\n"
		}
		return b.String()
	}
	for _, c := range r.Checks {
		st := "ok"
		if !c.OK {
			st = "degraded"
		}
		fmt.Fprintf(&b, "%s: %s", c.Name, st)
		if c.Note != "" {
			b.WriteRune(' ')
			b.WriteString(c.Note)
		}
		b.WriteRune('\n')
	}
	return b.String()
}

// Ctx carries dependencies for a health run.
type Ctx struct {
	ConfigDir string
	Tmux      *tmux.Client
	// If true, [BuildReport] opens the sqlite store and runs [inspect.Engine.Counts] (best effort).
	WithConsistency bool
}

// BuildReport loads config, validates it, and probes tmux for a [Report].
func (ctx Ctx) BuildReport(_ context.Context) *Report {
	r := &Report{}
	if strings.TrimSpace(ctx.ConfigDir) == "" {
		r.Errors = append(r.Errors, fmt.Errorf("config directory is not set"))
		r.Checks = append(r.Checks, Check{Name: "config", OK: false, Note: "no directory"})
		return r
	}

	tc := ctx.Tmux
	if tc == nil {
		tc = &tmux.Client{}
	}

	loaded, err := config.LoadDir(ctx.ConfigDir)
	if err != nil {
		r.Errors = append(r.Errors, fmt.Errorf("config: %w", err))
		r.Checks = append(r.Checks, Check{Name: "config", OK: false, Note: "load failed"})
		r.Checks = append(r.Checks, Check{Name: "state_db", OK: true, Note: "skipped (config not loaded)"})
	} else {
		valErr := config.Validate(loaded)
		if valErr != nil {
			r.Errors = append(r.Errors, fmt.Errorf("config validate: %w", valErr))
			r.Checks = append(r.Checks, Check{Name: "config", OK: false, Note: "invalid"})
		} else {
			r.Checks = append(r.Checks, Check{Name: "config", OK: true, Note: loaded.ConfigDir})
		}
		if loaded.Global.App.StateDB != "" {
			note, ok := checkStatePath(loaded.Global.App.StateDB)
			r.Checks = append(r.Checks, Check{Name: "state_db", OK: ok, Note: note})
		} else {
			r.Checks = append(r.Checks, Check{Name: "state_db", OK: true, Note: "not set (deferred to sqlite store)"})
		}
		if valErr == nil && ctx.WithConsistency {
			ld := loaded
			applyConsistencyChecks(context.Background(), &ld, tc, r)
		}
	}
	if !tc.IsAvailable() {
		r.Errors = append(r.Errors, fmt.Errorf("tmux: not on PATH or not found"))
		r.Checks = append(r.Checks, Check{Name: "tmux", OK: false, Note: "unavailable"})
	} else {
		ver, err := tc.Version(context.Background())
		if err != nil {
			r.Errors = append(r.Errors, err)
			r.Checks = append(r.Checks, Check{Name: "tmux", OK: false, Note: "version check failed"})
		} else {
			r.Checks = append(r.Checks, Check{Name: "tmux", OK: true, Note: "version " + ver})
		}
	}
	return r
}

func checkStatePath(dbPath string) (note string, ok bool) {
	abs := os.ExpandEnv(dbPath)
	abs = expandTildeHome(abs)
	if abs == "" {
		return "empty", false
	}
	abs = filepath.Clean(abs)
	dir := filepath.Dir(abs)
	if st, e := os.Stat(dir); e != nil {
		if os.IsNotExist(e) {
			if m := os.MkdirAll(dir, 0o755); m != nil {
				return m.Error(), false
			}
		} else {
			return "parent dir: " + e.Error(), false
		}
	} else if !st.IsDir() {
		return "parent not a directory", false
	}
	// file exists: must be openable for write
	if f, e := os.OpenFile(abs, os.O_WRONLY, 0o600); e == nil {
		_ = f.Close()
		return abs, true
	} else if os.IsNotExist(e) {
		f, cErr := os.Create(abs)
		if cErr != nil {
			return cErr.Error(), false
		}
		_ = f.Close()
		_ = os.Remove(abs)
		return "path creatable: " + abs, true
	} else {
		return e.Error(), false
	}
}

func expandTildeHome(p string) string {
	if p == "" || p[0] != '~' {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	if p == "~" {
		return home
	}
	if len(p) > 1 && (p[1] == '/' || p[1] == filepath.Separator) {
		return filepath.Join(home, p[2:])
	}
	// ~other user — not expanded
	return p
}

func applyConsistencyChecks(ctx context.Context, b *models.Bundle, tc *tmux.Client, r *Report) {
	p := config.StateDBPath(b.Global)
	st, err := state.Open(p)
	if err != nil {
		r.Errors = append(r.Errors, fmt.Errorf("consistency: state db: %w", err))
		r.Checks = append(r.Checks, Check{Name: "consistency", OK: false, Note: "could not open state: " + err.Error()})
		return
	}
	defer st.Close()
	en := inspect.NewEngine(b, st, tc)
	c, err := en.Counts(ctx)
	if err != nil {
		r.Checks = append(r.Checks, Check{Name: "consistency", OK: false, Note: err.Error()})
		return
	}
	if c.StateErr != "" {
		r.Checks = append(r.Checks, Check{Name: "consistency", OK: false, Note: c.StateErr})
		return
	}
	note := fmt.Sprintf("workspaces %d, healthy %d, stale %d, drifted %d, orphan tmux %d", c.Workspaces, c.Healthy, c.Stale, c.Drifted, c.OrphanTmux)
	deg := c.TmuxErr != "" || c.Stale > 0 || c.Drifted > 0 || c.OrphanTmux > 0
	if c.TmuxErr != "" {
		note = note + " (" + c.TmuxErr + ")"
	}
	r.Checks = append(r.Checks, Check{Name: "consistency", OK: !deg, Note: note})
}
