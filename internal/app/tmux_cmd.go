package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/joshuagrant/cockpit/internal/tmux"
)

// RunTmuxInspect prints tmux version (if any) and lists sessions in machine-readable form.
func RunTmuxInspect(w io.Writer) error {
	if w == nil {
		w = os.Stdout
	}
	c := &tmux.Client{}
	if !c.IsAvailable() {
		_, _ = io.WriteString(w, "tmux: not on PATH; install tmux to use this command.\n")
		return fmt.Errorf("tmux not found")
	}
	ver, err := c.Version(context.Background())
	if err != nil {
		_, _ = io.WriteString(w, "tmux: version: error: "+err.Error()+"\n")
	} else {
		_, _ = io.WriteString(w, "tmux: version: "+ver+"\n")
	}
	sess, err := c.ListSessions(context.Background())
	if err != nil {
		_, _ = io.WriteString(w, "list-sessions: "+err.Error()+"\n")
		return err
	}
	if len(sess) == 0 {
		_, _ = io.WriteString(w, "sessions: (none)\n")
		return nil
	}
	var b strings.Builder
	_, _ = b.WriteString("sessions:\n")
	for _, s := range sess {
		att := "no"
		if s.Attached {
			att = "yes"
		}
		fmt.Fprintf(&b, "  - id=%s name=%q attached=%s\n", s.ID, s.Name, att)
	}
	_, _ = w.Write([]byte(b.String()))
	return nil
}
