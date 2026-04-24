package config

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/joshuagrant/cockpit/pkg/models"
)

// StateDBPath returns the path for the runtime SQLite file. Expands ~ in app.state_db; if
// empty, fall back to a conventional default under the user home.
func StateDBPath(g models.Global) string {
	p := strings.TrimSpace(g.App.StateDB)
	if p == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return filepath.Join("~", ".local", "share", "blackframe", "state.db")
		}
		return filepath.Join(h, ".local", "share", "blackframe", "state.db")
	}
	p = os.ExpandEnv(p)
	if p != "" && p[0] == '~' {
		h, err := os.UserHomeDir()
		if err != nil {
			return p
		}
		if p == "~" {
			return filepath.Join(h, "state.db")
		}
		if len(p) > 1 && (p[1] == '/' || p[1] == filepath.Separator) {
			return filepath.Join(h, p[2:])
		}
	}
	return filepath.Clean(p)
}
