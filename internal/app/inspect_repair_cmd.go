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

// RunInspectSessions prints [inspect.SessionsReport] text or JSON.
func RunInspectSessions(w io.Writer, configDir string, asJSON bool) error {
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
	if asJSON {
		return WriteJSON(w, inspect.NewSessionsInspectionJSON(rep))
	}
	_, _ = io.WriteString(w, inspect.FormatSessionsReport(rep))
	return nil
}

// RunInspectWorkspace prints detailed inspect text or JSON.
func RunInspectWorkspace(w io.Writer, configDir, id string, asJSON bool) error {
	if w == nil {
		w = os.Stdout
	}
	b, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	en := inspect.NewEngine(b, st, &tmux.Client{})
	if asJSON {
		ws, binds, v, err := en.InspectFull(context.Background(), id)
		if err != nil {
			return err
		}
		var live *tmux.LiveSession
		if v.HasTmux {
			if ls, e2 := en.TC.ListLiveSession(context.Background(), ws.TmuxSession); e2 == nil {
				live = &ls
			}
		}
		return WriteJSON(w, inspect.NewWorkspaceInspectJSON(ws, binds, v, live))
	}
	v, err := en.InspectWorkspace(context.Background(), id)
	_, _ = io.WriteString(w, inspect.FormatWorkspace(v))
	return err
}

// RunRepairMarkStale runs mark-stale when the session is missing.
func RunRepairMarkStale(w io.Writer, configDir, id, reason string, asJSON bool) error {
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
	if asJSON {
		return WriteJSON(w, &inspect.RepairMarkStaleJSON{
			Command: "repair workspace", Action: "mark_stale", OK: true, WorkspaceID: id, Reason: reason,
		})
	}
	_, _ = fmt.Fprintf(w, "ok: marked workspace %q stale in sqlite (session was already gone)\n", id)
	return nil
}

// RunRepairRebind runs rebind-if-same-shape.
func RunRepairRebind(w io.Writer, configDir, id string, asJSON bool) error {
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
	if asJSON {
		return WriteJSON(w, &inspect.RepairRebindJSON{Command: "repair workspace", Action: "rebind", OK: true, Message: s, WorkspaceID: id})
	}
	_, _ = fmt.Fprintln(w, s)
	return nil
}

// RunOrphanList prints one orphan session per line or JSON.
func RunOrphanList(w io.Writer, configDir string, asJSON bool) error {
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
	if asJSON {
		return WriteJSON(w, &inspect.OrphanListJSON{Command: "repair orphan-sessions", Orphans: orph})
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
func RunOrphanRemove(w io.Writer, configDir, exact string, asJSON bool) error {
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
	if asJSON {
		return WriteJSON(w, &inspect.OrphanRemoveJSON{Command: "repair orphan-sessions", Action: "remove", OK: true, SessionKilled: exact})
	}
	_, _ = fmt.Fprintf(w, "ok: killed tmux session %q\n", exact)
	return nil
}

// RunWorkspaceListJSON lists workspaces as JSON.
func RunWorkspaceListJSON(w io.Writer, configDir string) error {
	if w == nil {
		w = os.Stdout
	}
	_, st, err := OpenStateFromConfigDir(configDir)
	if err != nil {
		return err
	}
	defer st.Close()
	rows, err := st.ListWorkspaces(context.Background())
	if err != nil {
		return err
	}
	return WriteJSON(w, NewWorkspaceListJSON(rows))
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
