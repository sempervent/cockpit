// blackframe is the tmux-backed homelab cockpit CLI (phase 1: config + health + tmux; TUI is later).
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/joshuagrant/cockpit/internal/app"
	"github.com/joshuagrant/cockpit/internal/logging"
)

func main() {
	logg := logging.NewDefault()
	rest, dir, err := parseArgs(os.Args[1:])
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "blackframe: %v\n", err)
		logg.Error("arg parse", "err", err)
		os.Exit(1)
	}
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
	case rest[0] == "doctor":
		if len(rest) > 1 {
			_, _ = fmt.Fprintln(os.Stderr, "blackframe doctor: unexpected arguments", strings.Join(rest[1:], " "))
			code = 1
			break
		}
		app.RunDoctor(os.Stdout, dir)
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
	case rest[0] == "workspace" && len(rest) == 2 && rest[1] == "list":
		if e := app.RunWorkspaceList(os.Stdout, dir); e != nil {
			_, _ = fmt.Fprintf(os.Stderr, "list: %v\n", e)
			code = 1
		}
	case rest[0] == "workspace" && len(rest) == 3 && rest[1] == "inspect":
		if e := app.RunWorkspaceInspect(os.Stdout, dir, rest[2]); e != nil {
			_, _ = fmt.Fprintf(os.Stderr, "inspect: %v\n", e)
			code = 1
		}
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
  blackframe [flags] <command>

Commands:
  doctor                     Print config + tmux + state path health
  config validate            Load and validate YAML
  tmux inspect              Show tmux version and list sessions
  open workspace <id>       Open template id or existing workspace id [--target-type k] --target-id id
  workspace list            List persisted workspaces
  workspace inspect <id>   Show workspace, bindings, tmux presence
  resume workspace <id>     If tmux session exists, last-attached; else mark stale
  help                       Show this help

Flags:
  -C, --config-dir <path>   Config directory (default: ./configs/examples or $BLACKFRAME_CONFIG_DIR)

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
