package app

import (
	"context"
	"io"
	"os"

	"github.com/joshuagrant/cockpit/internal/health"
	"github.com/joshuagrant/cockpit/internal/tmux"
)

// RunDoctor writes a health [health.Report] or JSON from [health.GatherDoctor].
func RunDoctor(w io.Writer, configDir string, asJSON bool) {
	if w == nil {
		w = os.Stdout
	}
	r, d := (health.Ctx{ConfigDir: configDir, Tmux: &tmux.Client{}, WithConsistency: true}).GatherDoctor(context.Background())
	if asJSON {
		_ = WriteJSON(w, d)
		return
	}
	_, _ = io.WriteString(w, r.String())
}
