# blackframe (cockpit)

**blackframe** is a [tmux](https://github.com/tmux/tmux)-backed **Go TUI** homelab cockpit: a **workspace orchestrator** and control plane that runs *real* terminal tools in tmux, not a terminal emulator. The repository name is `cockpit`; the binary and session prefix in examples are `blackframe`. See [AGENTS.md](AGENTS.md) and [SPEC.md](SPEC.md) for product rules and the full spec.

**Design law (phase 1 and onward):** tmux is the execution and persistence substrate. Tmux is only invoked from [`internal/tmux`](internal/tmux). There is no embedded PTY/terminal rendering for full-screen tools in this phase.

## Implemented in this phase

- Declarative YAML in a config directory: `config.yaml`, `hosts.yaml`, `clusters.yaml`, `projects.yaml`, `tools.yaml`, `workspaces.yaml`
- Load + validate with explicit types in [`internal/config`](internal/config) and [`pkg/models`](pkg/models)
- Tmux adapter in [`internal/tmux`](internal/tmux): `HasSession`, `ListSessions`, `NewSession`, `ListWindows`, `ListPanes`, `CapturePane`, `SwitchClient`, `Version` / `IsAvailable`
- Small CLI: `config validate`, `tmux inspect`, `doctor` (config + state path + tmux checks)
- Tests for config and tmux *parsing* (no live tmux in unit tests)
- Example configs: [`configs/examples/`](configs/examples)

## Not built yet

- Bubble Tea TUI, command palette, session inspector screen
- SQLite / workspace bindings / runtime state
- Tool launcher and layout engine
- [Ctrl-a](https://en.wikipedia.org/wiki/Control-a) is intentionally unused as an app prefix; keymaps are only hinted in config for now

## Requirements

- Go 1.22+ (see `go.mod`)
- [tmux](https://github.com/tmux/tmux) on `PATH` for `tmux inspect` and for `doctor` to report a healthy tmux (optional for `config validate` alone)
- macOS or Linux (paths and health checks are written with both in mind)

## Build

```sh
go build -o blackframe ./cmd/blackframe
# or
make build
```

## Run (from the repository root)

The default config directory is `./configs/examples` unless you set `BLACKFRAME_CONFIG_DIR` or use `-C`.

```sh
# Validate the example set (prints counts on success)
go run ./cmd/blackframe config validate
go run ./cmd/blackframe -C /path/to/config/dir config validate

# Print tmux version and list sessions (fails with a clear error if tmux is missing)
go run ./cmd/blackframe tmux inspect

# Health: config load+validate, state DB path, tmux binary/version
go run ./cmd/blackframe doctor
```

**Environment**

| Variable | Purpose |
|----------|--------|
| `BLACKFRAME_CONFIG_DIR` | Default config directory (overridden by `-C`) |
| `BLACKFRAME_LOG` or `LOG` | `debug`, `info`, `warn`, `error` for the default logger (CLI uses structured logs to stderr) |

## Example config layout

Point `-C` at a directory that contains at least `config.yaml`. Other files, if present, are merged. Shapes follow the “Configuration files” section in [SPEC.md](SPEC.md); the checked-in [`configs/examples/`](configs/examples) directory is valid and is used by the [`internal/config` tests](internal/config/loader_test.go).

## Tests

```sh
go test ./...
```

Tmux *command* tests are not run against a live server in CI by default; adapters are covered via parsing unit tests. You can run `blackframe tmux inspect` or `go test` with local tmux to sanity-check the binary path.

## Next steps (suggested)

1. Implement [`internal/workspaces`](internal/workspaces) + minimal [`internal/state`](internal/state) (SQLite) and tie templates to `tmux new-session` + splits.
2. Add a minimal Bubble Tea shell: home + palette only, driving the same actions used here.

## License

See [LICENSE](LICENSE).
