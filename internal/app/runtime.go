package app

import (
	"fmt"
	"os"

	"github.com/joshuagrant/cockpit/internal/config"
	"github.com/joshuagrant/cockpit/internal/state"
	"github.com/joshuagrant/cockpit/pkg/models"
)

// OpenStateFromConfigDir loads YAML, resolves the SQLite path, and opens the state store.
// Caller must close the store.
func OpenStateFromConfigDir(dir string) (b *models.Bundle, st *state.Store, err error) {
	bun, err := config.LoadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	if e := config.Validate(bun); e != nil {
		return nil, nil, e
	}
	p := config.StateDBPath(bun.Global)
	st, err = state.Open(p)
	if err != nil {
		return nil, nil, fmt.Errorf("state db %q: %w", p, err)
	}
	return &bun, st, nil
}

// MustExpandConfigDir returns the default when empty.
func MustExpandConfigDir(dir string) string {
	if dir == "" {
		dir = os.Getenv("BLACKFRAME_CONFIG_DIR")
	}
	if dir == "" {
		dir = "configs/examples"
	}
	return dir
}
