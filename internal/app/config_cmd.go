// Package app wires subcommands. Presentation stays in cmd; orchestration is here and in [internal/health] / [internal/config].
package app

import (
	"fmt"
	"io"
	"os"

	"github.com/joshuagrant/cockpit/internal/config"
)

// ValidateConfig dir loads the bundle and returns [config.Validate] output.
func ValidateConfig(dir string) error {
	if dir == "" {
		return fmt.Errorf("config directory is empty (use --config-dir or BLACKFRAME_CONFIG_DIR)")
	}
	b, err := config.LoadDir(dir)
	if err != nil {
		return err
	}
	return config.Validate(b)
}

// ValidateConfigPrint loads once, validates, and on success prints a one-line summary to w.
func ValidateConfigPrint(w io.Writer, dir string) error {
	if w == nil {
		w = os.Stdout
	}
	if dir == "" {
		return fmt.Errorf("config directory is empty (use --config-dir or BLACKFRAME_CONFIG_DIR)")
	}
	b, err := config.LoadDir(dir)
	if err != nil {
		return err
	}
	if v := config.Validate(b); v != nil {
		return v
	}
	_, _ = fmt.Fprintf(w, "config %q: ok (%d hosts, %d clusters, %d projects, %d tools, %d templates)\n",
		b.ConfigDir, len(b.Hosts), len(b.Clusters), len(b.Projects), len(b.Tools), len(b.Templates),
	)
	return nil
}
