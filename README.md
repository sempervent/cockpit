# blackframe (cockpit)

**blackframe** is a [tmux](https://github.com/tmux/tmux)-backed **Go TUI** homelab cockpit: a **workspace orchestrator** and control plane that runs *real* terminal tools in tmux, not a terminal emulator. The repository name is `cockpit`; the binary and session prefix in examples are `blackframe`. See [AGENTS.md](AGENTS.md) and [SPEC.md](SPEC.md) for product rules and the full spec.

**Design law:** **tmux is the execution and persistence substrate.** Tmux is only executed from [`internal/tmux`](internal/tmux). There is no embedded PTY/terminal rendering for full-screen tools.

## What is implemented (workspace spine)

- Declarative YAML under a config directory: `config.yaml` (incl. `app.state_db`), `hosts.yaml`, `clusters.yaml`, `projects.yaml`, `tools.yaml`, `workspaces.yaml` — see the “Configuration files” section in [SPEC.md](SPEC.md).
- **Runtime state (SQLite),** in [`internal/state`](internal/state): `workspaces`, `pane_bindings`, `workspace_events`; migrations v1–v2 (v2 adds `last_inspected_at`, `stale_reason`, `reconcile_note` on `workspaces`), unique `(template_id, target_type, target_id)`.
- **Workspace services** in [`internal/workspaces`](internal/workspaces): template + target resolution; **launch plan** (session name, windows, panes, rendered `sh -c` commands from tools.yaml); `ApplyPlan` drives tmux via **only** the adapter; **reopen** rebuilds a session when the DB record exists but tmux is empty.
- **Inspection** in [`internal/inspect`](internal/inspect): correlates SQLite, config, and live [`internal/tmux`](internal/tmux) (windows and panes per session via [`ListLiveSession`](internal/tmux/livesession.go)); classifies **healthy** / **stale** (DB row, tmux session gone) / **drifted** (session exists but pane counts or `pane_id` sets differ) / **orphan** tmux (prefix `session_prefix-…` and no `workspaces.tmux_session` match).
- **Target resolution** in [`internal/targets`](internal/targets) for `host`, `cluster`, and `project` (from YAML registries).
- **JSON output** ([`--json`](#json-output-and-scripting)) for doctor, inspect, `workspace list`/`inspect`, and repair subcommands — stable structs in [`internal/health/doctor_data.go`](internal/health/doctor_data.go) and [`internal/inspect/jsonout.go`](internal/inspect/jsonout.go), written via [`internal/app/jsonwriter.go`](internal/app/jsonwriter.go). Success prints **one** JSON value on stdout; failures use **stderr** and a non-zero exit (no JSON error envelope in this phase).
- **CLI** (text default; no thick TUI in this pass): `config validate`, `tmux inspect`, **doctor** (includes sqlite↔tmux **consistency** counts), plus:
  - `open workspace <template-id | workspace-id> [--target-type T] --target-id ID`
  - `workspace list`, `workspace inspect <id>` (full inspect text; same as `inspect workspace <id>`)
  - `inspect sessions` — all workspaces, pane **DB vs live** summary, **orphan** session names
  - `inspect workspace <id>` — detailed per-pane line-up
  - `repair workspace <id> --mark-stale` — only if tmux has **no** that session; records `stale_reason` (refuses if session still exists)
  - `repair workspace <id> --rebind-if-same-plan` — rewrites `pane_bindings` to live `pane_id` / window index when **per-window** pane **counts** match the current **template+target** plan; refuses if shape differs
  - `repair orphan-sessions --list` / `repair orphan-sessions --remove <exact-tmux-name>` — **remove** only for prefix-managed names **not** bound in SQLite, and only when the name appears in the current `--list` (kills the tmux session)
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

- Bubble Tea home/palette, **rich** TUI session inspector, plugins, web UI, hook daemons, or embedded terminal emulation.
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
# or: go run ./cmd/blackframe inspect workspace <id>
go run ./cmd/blackframe inspect sessions

# Stale / drift / repair (read semantics below)
go run ./cmd/blackframe repair workspace <id> --mark-stale
go run ./cmd/blackframe repair workspace <id> --rebind-if-same-plan
go run ./cmd/blackframe repair orphan-sessions --list
go run ./cmd/blackframe repair orphan-sessions --remove blackframe-orphan-example

# If the tmux session is still there
go run ./cmd/blackframe resume workspace <workspace-id>
```

**Truth model (stale, drift, orphan, ownership)**

- **App-owned tmux session** names: `session_prefix` + `-` + **workspace id** (see above), e.g. `blackframe-foo--host--a`. A bare `blackframe` session (no id suffix) is **not** treated as managed. Detection uses **prefix + hyphen + more characters**; keep names aligned with [SessionName](internal/workspaces/naming.go).
- **stale (workspace row):** SQLite says `tmux_session` X, and `has-session` for X is false. DB `status` may be updated by `resume` or **repair --mark-stale** with a `stale_reason` string.
- **drifted:** Session exists, but the set of `#{pane_id}` in tmux does not match stored `pane_bindings` (or counts differ), e.g. manual splits or a killed pane.
- **orphan (tmux):** A session name matches the managed **prefix** pattern but **no** `workspaces.tmux_session` equals that name. Not auto-deleted; use `repair orphan-sessions --list` and optional `--remove` (explicit, exact name, must still appear in the list).
- **rebind** does not recreate layout; it only reassociates **existing** layout rows in SQLite to live `pane_id`s when the **per-window** pane count matches the **current** `BuildPlan` for the stored `template_id`+target. If you reordered/renamed windows in tmux, rebind is **refused** until the shape matches.

| Env / flag | Role |
|------------|------|
| `BLACKFRAME_CONFIG_DIR` or `-C` / `--config-dir` | Config directory (YAML set) |
| `BLACKFRAME_LOG` or `LOG` | Log level: debug, info, warn, error |

### JSON output and scripting

Pass **`--json`** on supported commands to print **indented JSON** to stdout (default remains human text). The flag may appear anywhere in the command arguments (e.g. `blackframe doctor --json` or `blackframe --json doctor` after config flags). **Errors** are not wrapped as JSON: they go to **stderr** and the process exits non-zero, leaving stdout clean for successful pipelines.

| Command | JSON shape (package / type) |
|---------|----------------|
| `doctor --json` | [`health.DoctorData`](internal/health/doctor_data.go) — `degraded`, `config`, `state_db`, `tmux`, `consistency` ([`CountsJSON`](internal/health/doctor_data.go)), `errors`, `remediate` |
| `inspect sessions --json` | [`inspect.SessionsInspectionJSON`](internal/inspect/jsonout.go) — `workspaces[]`, `orphan_sessions`, `summary`, `warnings` |
| `inspect workspace <id> --json` | [`inspect.WorkspaceInspectJSON`](internal/inspect/jsonout.go) — `workspace` (row), `pane_bindings`, `correlation`, optional `live_tmux` (windows + panes) |
| `workspace list --json` | [`app.WorkspaceListJSON`](internal/app/workspaces_json.go) — `workspaces[]` with row fields |
| `workspace inspect <id> --json` | same as `inspect workspace` |
| `repair workspace <id> --mark-stale --json` | [`inspect.RepairMarkStaleJSON`](internal/inspect/jsonout.go) |
| `repair workspace <id> --rebind-if-same-plan --json` | [`inspect.RepairRebindJSON`](internal/inspect/jsonout.go) |
| `repair orphan-sessions --list --json` | [`inspect.OrphanListJSON`](internal/inspect/jsonout.go) |
| `repair orphan-sessions --remove <n> --json` | [`inspect.OrphanRemoveJSON`](internal/inspect/jsonout.go) |

**Examples with [jq](https://jqlang.org/):**

```sh
# Overall health + consistency counts
go run ./cmd/blackframe doctor --json | jq '.degraded, .consistency'

# Orphan session names only
go run ./cmd/blackframe inspect sessions --json | jq -r '.orphan_sessions[]'

# Workspace row from DB
go run ./cmd/blackframe workspace list --json | jq '.workspaces[0].id'
```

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
