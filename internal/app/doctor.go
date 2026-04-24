package app

import (
	"context"
	"io"
	"os"

	"github.com/joshuagrant/cockpit/internal/health"
	"github.com/joshuagrant/cockpit/internal/tmux"
)

// RunDoctor writes a health [health.Report] to w.
func RunDoctor(w io.Writer, configDir string) {
	if w == nil {
		w = os.Stdout
	}
	rep := (health.Ctx{ConfigDir: configDir, Tmux: &tmux.Client{}, WithConsistency: true}).BuildReport(context.Background())
	_, _ = io.WriteString(w, rep.String())
}
