package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/joshuagrant/cockpit/internal/inspect"
	"github.com/joshuagrant/cockpit/internal/tmux"
)

// RunInspectSessions prints [inspect.SessionsReport] text.
func RunInspectSessions(w io.Writer, configDir string) error {
	if w == nil {
		w = os.Stdout
	}
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	en := inspect.NewEngine(b, st, &tmux.Client{})
	rep, err := en.BuildSessionsReport(context.Background())
	if err != nil {
		return err
	}
	_, _ = io.WriteString(w, inspect.FormatSessionsReport(rep))
	return nil
}

// RunInspectWorkspace prints detailed [inspect.FormatWorkspace] for one id.
func RunInspectWorkspace(w io.Writer, configDir, id string) error {
	if w == nil {
		w = os.Stdout
	}
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	en := inspect.NewEngine(b, st, &tmux.Client{})
	v, err := en.InspectWorkspace(context.Background(), id)
	_, _ = io.WriteString(w, inspect.FormatWorkspace(v))
	return err
}

// RunRepairMarkStale runs mark-stale when the session is missing.
func RunRepairMarkStale(w io.Writer, configDir, id, reason string) error {
	if w == nil {
		w = os.Stdout
	}
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	en := inspect.NewEngine(b, st, &tmux.Client{})
	if err := en.MarkWorkspaceStaleIfGone(context.Background(), id, reason); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "ok: marked workspace %q stale in sqlite (session was already gone)\n", id)
	return nil
}

// RunRepairRebind runs rebind-if-same-shape.
func RunRepairRebind(w io.Writer, configDir, id string) error {
	if w == nil {
		w = os.Stdout
	}
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	en := inspect.NewEngine(b, st, &tmux.Client{})
	s, err := en.TryRebindIfSameShape(context.Background(), id)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintln(w, s)
	return nil
}

// RunOrphanList prints one orphan session per line.
func RunOrphanList(w io.Writer, configDir string) error {
	if w == nil {
		w = os.Stdout
	}
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	en := inspect.NewEngine(b, st, &tmux.Client{})
	orph, err := en.ListOrphanSessionNames(context.Background())
	if err != nil {
		return err
	}
	if len(orph) == 0 {
		_, _ = io.WriteString(w, "(no orphan blackframe-prefixed tmux sessions, or tmux unavailable)\n")
		return nil
	}
	for _, s := range orph {
		_, _ = fmt.Fprintln(w, s)
	}
	return nil
}

// RunOrphanRemove kills an orphan session after safety checks.
func RunOrphanRemove(w io.Writer, configDir, exact string) error {
	if w == nil {
		w = os.Stdout
	}
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	en := inspect.NewEngine(b, st, &tmux.Client{})
	if err := en.KillOrphanSession(context.Background(), exact); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "ok: killed tmux session %q\n", exact)
	return nil
}

// ParseRepairFlags extracts --mark-stale, --rebind-if-same-plan, --reason, --remove for repair subcommands.
func ParseRepairFlags(args []string) (rest []string, markStale, rebind bool, reason, remove string) {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--mark-stale":
			markStale = true
		case "--rebind-if-same-plan":
			rebind = true
		case "--reason":
			if i+1 < len(args) {
				reason = args[i+1]
				i++
			}
		case "--remove":
			if i+1 < len(args) {
				remove = args[i+1]
				i++
			}
		default:
			if strings.HasPrefix(args[i], "--reason=") {
				reason = strings.TrimPrefix(args[i], "--reason=")
			} else {
				rest = append(rest, args[i])
			}
		}
	}
	return
}
