// blackframe is the tmux-backed homelab cockpit CLI and Bubble Tea control shell.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/joshuagrant/cockpit/internal/app"
	"github.com/joshuagrant/cockpit/internal/logging"
	"github.com/joshuagrant/cockpit/internal/ui"
)

func main() {
	logg := logging.NewDefault()
	rest, dir, err := parseArgs(os.Args[1:])
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "blackframe: %v\n", err)
		logg.Error("arg parse", "err", err)
		os.Exit(1)
	}
	rest, asJSON := app.ParseJSONFlag(rest)
	if a, aerr := filepath.Abs(dir); aerr == nil {
		dir = a
	}
	if len(rest) == 0 {
		usage(os.Stdout)
		os.Exit(0)
	}
	if rest[0] == "help" {
		usage(os.Stdout)
		os.Exit(0)
	}

	var code int
	switch {
	case rest[0] == "tui":
		if len(rest) > 1 {
			_, _ = fmt.Fprintln(os.Stderr, "blackframe tui: unexpected arguments", strings.Join(rest[1:], " "))
			code = 1
			break
		}
		if _, e := ui.NewApp(dir).Run(); e != nil {
			_, _ = fmt.Fprintf(os.Stderr, "tui: %v\n", e)
			logg.Error("tui", "err", e)
			code = 1
		}
	case rest[0] == "doctor":
		if len(rest) > 1 {
			_, _ = fmt.Fprintln(os.Stderr, "blackframe doctor: unexpected arguments", strings.Join(rest[1:], " "))
			code = 1
			break
		}
		app.RunDoctor(os.Stdout, dir, asJSON)
	case rest[0] == "config" && len(rest) == 2 && rest[1] == "validate":
		if e := app.ValidateConfigPrint(os.Stdout, dir); e != nil {
			_, _ = fmt.Fprintf(os.Stderr, "config: %v\n", e)
			logg.Error("config validate", "err", e)
			code = 1
		}
	case rest[0] == "tmux" && len(rest) == 2 && rest[1] == "inspect":
		if e := app.RunTmuxInspect(os.Stdout); e != nil {
			code = 1
		}
	case rest[0] == "open" && len(rest) > 2 && rest[1] == "workspace":
		name := rest[2]
		extra, tt, tid := app.ParseTargetFlags(rest[3:])
		if len(extra) > 0 {
			_, _ = fmt.Fprintln(os.Stderr, "unexpected args after `open workspace`:", strings.Join(extra, " "))
			code = 1
			break
		}
		if e := app.RunOpenWorkspace(os.Stdout, dir, name, tt, tid); e != nil {
			_, _ = fmt.Fprintf(os.Stderr, "open: %v\n", e)
			logg.Error("open workspace", "err", e)
			code = 1
		}
	case rest[0] == "open" && len(rest) > 2 && rest[1] == "template":
		name := rest[2]
		extra, tt, tid := app.ParseTargetFlags(rest[3:])
		if len(extra) > 0 {
			_, _ = fmt.Fprintln(os.Stderr, "unexpected args after `open template`:", strings.Join(extra, " "))
			code = 1
			break
		}
		if e := app.RunOpenTemplate(os.Stdout, dir, name, tt, tid); e != nil {
			_, _ = fmt.Fprintf(os.Stderr, "open: %v\n", e)
			logg.Error("open template", "err", e)
			code = 1
		}
	case rest[0] == "template" && len(rest) >= 2:
		switch rest[1] {
		case "validate":
			path, format, _, extra := app.ParseTemplateImportFlags(rest[2:])
			if path == "" || len(extra) > 0 {
				_, _ = fmt.Fprintln(os.Stderr, "usage: template validate <path> [--format yaml|json|toml|hcl]")
				code = 1
				break
			}
			if e := app.RunTemplateValidate(os.Stdout, path, format); e != nil {
				_, _ = fmt.Fprintf(os.Stderr, "template validate: %v\n", e)
				code = 1
			}
		case "import":
			path, format, storeRaw, extra := app.ParseTemplateImportFlags(rest[2:])
			if path == "" || len(extra) > 0 {
				_, _ = fmt.Fprintln(os.Stderr, "usage: template import <path> [--format yaml|json|toml|hcl] [--store-raw]")
				code = 1
				break
			}
			if e := app.RunTemplateImport(os.Stdout, dir, path, format, storeRaw); e != nil {
				_, _ = fmt.Fprintf(os.Stderr, "template import: %v\n", e)
				code = 1
			}
		case "list":
			if len(rest) > 2 {
				_, _ = fmt.Fprintln(os.Stderr, "template list: unexpected arguments")
				code = 1
				break
			}
			if e := app.RunTemplateList(os.Stdout, dir, asJSON); e != nil {
				_, _ = fmt.Fprintf(os.Stderr, "template list: %v\n", e)
				code = 1
			}
		case "show":
			if len(rest) < 3 {
				_, _ = fmt.Fprintln(os.Stderr, "usage: template show <template-id> [--json]")
				code = 1
				break
			}
			id := rest[2]
			showJSON := asJSON
			for _, a := range rest[3:] {
				if a == "--json" {
					showJSON = true
				}
			}
			if e := app.RunTemplateShow(os.Stdout, dir, id, showJSON); e != nil {
				_, _ = fmt.Fprintf(os.Stderr, "template show: %v\n", e)
				code = 1
			}
		case "export":
			if len(rest) < 3 {
				_, _ = fmt.Fprintln(os.Stderr, "usage: template export <ref> [--format json|yaml|toml]")
				code = 1
				break
			}
			id := rest[2]
			fmtVal, extra := app.ParseExportFormat(rest[3:])
			if len(extra) > 0 {
				_, _ = fmt.Fprintln(os.Stderr, "template export: unexpected:", strings.Join(extra, " "))
				code = 1
				break
			}
			if e := app.RunTemplateExport(os.Stdout, dir, id, fmtVal); e != nil {
				_, _ = fmt.Fprintf(os.Stderr, "template export: %v\n", e)
				code = 1
			}
		default:
			_, _ = fmt.Fprintln(os.Stderr, "unknown template subcommand:", rest[1])
			code = 1
		}
	case rest[0] == "workspace" && len(rest) == 2 && rest[1] == "list":
		if e := app.RunWorkspaceList(os.Stdout, dir, asJSON); e != nil {
			_, _ = fmt.Fprintf(os.Stderr, "list: %v\n", e)
			code = 1
		}
	case rest[0] == "workspace" && len(rest) == 3 && rest[1] == "inspect":
		if e := app.RunInspectWorkspace(os.Stdout, dir, rest[2], asJSON); e != nil {
			_, _ = fmt.Fprintf(os.Stderr, "inspect: %v\n", e)
			code = 1
		}
	case rest[0] == "inspect" && len(rest) == 2 && rest[1] == "sessions":
		if e := app.RunInspectSessions(os.Stdout, dir, asJSON); e != nil {
			_, _ = fmt.Fprintf(os.Stderr, "inspect: %v\n", e)
			code = 1
		}
	case rest[0] == "inspect" && len(rest) >= 3 && rest[1] == "workspace":
		if e := app.RunInspectWorkspace(os.Stdout, dir, rest[2], asJSON); e != nil {
			_, _ = fmt.Fprintf(os.Stderr, "inspect: %v\n", e)
			code = 1
		}
	case rest[0] == "repair" && len(rest) >= 3 && rest[1] == "workspace":
		wid := rest[2]
		rrest, markStale, rebind, reason, _ := app.ParseRepairFlags(rest[3:])
		if len(rrest) > 0 {
			_, _ = fmt.Fprintln(os.Stderr, "unexpected args:", strings.Join(rrest, " "))
			code = 1
			break
		}
		switch {
		case markStale && !rebind:
			if e := app.RunRepairMarkStale(os.Stdout, dir, wid, reason, asJSON); e != nil {
				_, _ = fmt.Fprintf(os.Stderr, "repair: %v\n", e)
				code = 1
			}
		case rebind && !markStale:
			if e := app.RunRepairRebind(os.Stdout, dir, wid, asJSON); e != nil {
				_, _ = fmt.Fprintf(os.Stderr, "repair: %v\n", e)
				code = 1
			}
		default:
			_, _ = fmt.Fprintln(os.Stderr, "repair workspace: specify exactly one of --mark-stale or --rebind-if-same-plan")
			code = 1
		}
	case rest[0] == "repair" && len(rest) >= 3 && rest[1] == "orphan-sessions":
		if len(rest) == 3 && rest[2] == "--list" {
			if e := app.RunOrphanList(os.Stdout, dir, asJSON); e != nil {
				_, _ = fmt.Fprintf(os.Stderr, "repair: %v\n", e)
				code = 1
			}
			break
		}
		if len(rest) == 4 && rest[2] == "--remove" {
			if e := app.RunOrphanRemove(os.Stdout, dir, rest[3], asJSON); e != nil {
				_, _ = fmt.Fprintf(os.Stderr, "repair: %v\n", e)
				code = 1
			}
			break
		}
		// allow --list --json via stripped order: "repair" "orphan-sessions" "--list" is len 3, already handled. For "--json" stripped early, asJSON is set. Good.
		_, _ = fmt.Fprintln(os.Stderr, "repair orphan-sessions: use --list or --remove <exact-session-name>")
		code = 1
	case rest[0] == "resume" && len(rest) == 3 && rest[1] == "workspace":
		if e := app.RunResumeWorkspace(os.Stdout, dir, rest[2]); e != nil {
			_, _ = fmt.Fprintf(os.Stderr, "resume: %v\n", e)
			code = 1
		}
	default:
		_, _ = fmt.Fprintf(os.Stderr, "unknown command: %s\n", strings.Join(rest, " "))
		usage(os.Stderr)
		code = 1
	}
	os.Exit(code)
}

func usage(w io.Writer) {
	if w == nil {
		w = os.Stderr
	}
	_, _ = io.WriteString(w, `blackframe — tmux-backed homelab cockpit (workspace + config + health)

Usage:
  blackframe [flags] <command> [--json]

Commands:
  tui                        Launch Bubble Tea cockpit shell
  doctor                     Config + tmux + state + SQLite/tmux consistency (best effort)
  config validate            Load and validate YAML
  tmux inspect              Show tmux version and list sessions
  open workspace <id>       Open template or workspace id [--target-type k] --target-id id
  open template <id>        Same as open workspace (resolves imported DB template or config template)
  template validate <path> [--format yaml|json|toml|hcl]
  template import <path>   [--format ...] [--store-raw]
  template list             Templates stored in SQLite (imported)
  template show <id>       [--json] normalized IR from DB
  template export <ref>    [--format json|yaml|toml]  (normalized IR export)
  workspace list            List persisted workspaces
  workspace inspect <id>    Detailed inspect (same as: inspect workspace <id>)
  inspect sessions         Correlate all workspaces, pane counts, and orphan tmux
  inspect workspace <id>   Detailed consistency + bindings vs live panes
  repair workspace <id> --mark-stale | --rebind-if-same-plan  [--reason text]
  repair orphan-sessions --list | --remove <exact-tmux-session>
  resume workspace <id>     If tmux session exists, last-attached; else mark stale
  help                       Show this help

Flags:
  -C, --config-dir <path>   Config directory (default: ./configs/examples or $BLACKFRAME_CONFIG_DIR)
  --json                    Print JSON to stdout (supported on doctor, inspect, workspace list/inspect, repair*)

Env:
  BLACKFRAME_CONFIG_DIR  Default config directory when -C is not given
  BLACKFRAME_LOG, LOG   Log level: debug, info, warn, error
`)
}

func parseArgs(args []string) (rest []string, configDir string, err error) {
	dir := os.Getenv("BLACKFRAME_CONFIG_DIR")
	i := 0
	for i < len(args) {
		a := args[i]
		switch {
		case a == "-C" || a == "--config-dir":
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("flag %s: missing value", a)
			}
			i++
			dir = args[i]
		case strings.HasPrefix(a, "--config-dir="):
			dir = strings.TrimPrefix(a, "--config-dir=")
		default:
			rest = append(rest, a)
		}
		i++
	}
	if dir == "" {
		dir = "configs/examples"
	}
	return rest, dir, nil
}
