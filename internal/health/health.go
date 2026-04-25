// Package health aggregates high-level health checks (config, tmux, state path, optional consistency).
package health

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joshuagrant/cockpit/internal/tmux"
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
