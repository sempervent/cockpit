# blackframe (cockpit)

**blackframe** is a [tmux](https://github.com/tmux/tmux)-backed **Go TUI** homelab cockpit: a **workspace orchestrator** and control plane that runs *real* terminal tools in tmux, not a terminal emulator. The repository name is `cockpit`; the binary and session prefix in examples are `blackframe`. See [AGENTS.md](AGENTS.md) and [SPEC.md](SPEC.md) for product rules and the full spec.

**Design law:** **tmux is the execution and persistence substrate.** Tmux is only executed from [`internal/tmux`](internal/tmux). There is no embedded PTY/terminal rendering for full-screen tools.

## What is implemented (workspace spine)

- Declarative YAML under a config directory: `config.yaml` (incl. `app.state_db`), `hosts.yaml`, `clusters.yaml`, `projects.yaml`, `tools.yaml`, `workspaces.yaml` — see the “Configuration files” section in [SPEC.md](SPEC.md).
- **Runtime state (SQLite),** in [`internal/state`](internal/state): `workspaces`, `pane_bindings`, `workspace_events`; schema in migration v1, unique `(template_id, target_type, target_id)` to pin one record per target.
- **Workspace services** in [`internal/workspaces`](internal/workspaces): template + target resolution; **launch plan** (session name, windows, panes, rendered `sh -c` commands from tools.yaml); `ApplyPlan` drives tmux via **only** the adapter; **reopen** rebuilds a session when the DB record exists but tmux is empty.
- **Target resolution** in [`internal/targets`](internal/targets) for `host`, `cluster`, and `project` (from YAML registries).
- **CLI** (text only; no Bubble Tea shell in this step): `config validate`, `tmux inspect`, `doctor`, plus:
  - `open workspace <template-id | workspace-id> [--target-type T] --target-id ID`
  - `workspace list`, `workspace inspect <id>`
  - `resume workspace <id>`
- **Tests** for state, plan/split, naming, targets, and existing config/tmux parsers.

**Session / workspace names**

- **Workspace id (persisted):** slug of the form `template--targetType--targetId` with safe characters, plus `-2`, `-3`, … on rare collision.
- **tmux session name:** `{session_prefix}-{workspace-id}` (e.g. `blackframe-cluster-triage--cluster--homelab`) so `session:0` targets are unambiguous (a colon in the name would be parsed as session/window by tmux).

**Split semantics (intentional subset)**

- First pane in each window: full window; no `split` field.
- Further panes: `split: right` → horizontal split (`split-window` `-h` in tmux: new pane to the side) or `split: bottom` / default → vertical split (`-v`, new pane below the **previously** created pane in that window, chasing the list order).
- `split: left` / `top` and other values fail at **plan** time with a clear error.

**Resume vs open**

- **`resume workspace <id>`** only checks that the tmux session in the DB still exists, updates `last_attached` if so, and sets `status` to `stale` if the server has no such session. It **does not** recreate tmux.
- **`open workspace …`** creates or, if a row for that template+target already exists, reuses: if the session is missing, the layout is **rebuilt** (see `reopen` / `RepairSamePlan`).

**Still not built (by design in this pass)**

- Bubble Tea home/palette, session **inspector** UI, “large” TUI, plugins, web UI, hooks, or embedded terminal emulation.
- [Ctrl-a](https://en.wikipedia.org/wiki/Control-a) is intentionally unused as an app prefix; keymap hints in config are not enforced here.

## Requirements

- Go 1.22+ (see `go.mod`)
- [tmux](https://github.com/tmux/tmux) on `PATH` to **open** or **rebuild** workspaces; `config validate` alone does not need tmux.
- macOS or Linux.

## Build

```sh
go build -o blackframe ./cmd/blackframe
# or
make build
```

## Run (from the repository root)

Default config directory: `./configs/examples` unless you set `BLACKFRAME_CONFIG_DIR` or `-C`. The SQLite file defaults to `~/.local/share/blackframe/state.db` (with parent dirs created when needed) unless overridden in `config.yaml`’s `app.state_db`.

```sh
go run ./cmd/blackframe config validate
go run ./cmd/blackframe doctor
go run ./cmd/blackframe tmux inspect
```

**Workspace / runtime**

```sh
# Example: project workspace (set projects.yaml path to a real directory on your machine)
go run ./cmd/blackframe open workspace project-coding --target-type project --target-id onnx-grafana

# Example: host (adjust ids to your hosts.yaml)
go run ./cmd/blackframe open workspace host-debug --target-type host --target-id pi-k3s-0

# Example: cluster (k9s, kubectl, etc. in panes; requires those binaries)
go run ./cmd/blackframe open workspace cluster-triage --target-type cluster --target-id homelab

# When the template only allows one target type, you can omit --target-type
go run ./cmd/blackframe open workspace project-coding --target-id onnx-grafana

go run ./cmd/blackframe workspace list
go run ./cmd/blackframe workspace inspect <workspace-id>

# If the tmux session is still there
go run ./cmd/blackframe resume workspace <workspace-id>
```

| Env / flag | Role |
|------------|------|
| `BLACKFRAME_CONFIG_DIR` or `-C` / `--config-dir` | Config directory (YAML set) |
| `BLACKFRAME_LOG` or `LOG` | Log level: debug, info, warn, error |

## Tests

```sh
go test ./...
```

Unit tests do not require a live tmux server; to smoke-test layout, run the `open workspace` command with tmux available.

## Next steps (suggested)

- Minimal Bubble Tea layer (home + palette only) that calls the same `internal/workspaces` and `internal/state` code paths; keep UI thin.
- Deeper `Split` and window placement options, plus automated repair policies beyond “open to rebuild”.

## License

See [LICENSE](LICENSE).
