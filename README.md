# blackframe (cockpit)

**blackframe** is a [tmux](https://github.com/tmux/tmux)-backed **Go TUI** homelab cockpit: a **workspace orchestrator** and control plane that runs *real* terminal tools in tmux, not a terminal emulator. The repository name is `cockpit`; the binary and session prefix in examples are `blackframe`. See [AGENTS.md](AGENTS.md) and [SPEC.md](SPEC.md) for product rules and the full spec.

**Design law:** **tmux is the execution and persistence substrate.** Tmux is only executed from [`internal/tmux`](internal/tmux). There is no embedded PTY/terminal rendering for full-screen tools.

**Coding agents:** scoped field manuals live under [`skills/`](skills/) — start from [`AGENT_SKILLS.md`](AGENT_SKILLS.md).

## What is implemented (workspace spine)

- Declarative YAML under a config directory: `config.yaml` (incl. `app.state_db`), `hosts.yaml`, `clusters.yaml`, `projects.yaml`, `tools.yaml`, `workspaces.yaml` — see the “Configuration files” section in [SPEC.md](SPEC.md).
- **Runtime state (SQLite),** in [`internal/state`](internal/state): `workspaces`, `pane_bindings`, `workspace_events`, `templates`; migrations v1–v4 (v2 adds inspect columns on `workspaces`; v3 adds `templates`; v4 adds indexed **`logical_id`** for operator-facing template lookup).
- **Workspace services** in [`internal/workspaces`](internal/workspaces): template + target resolution; **launch plan** (session name, windows, panes, rendered `sh -c` commands from tools.yaml); `ApplyPlan` drives tmux via **only** the adapter; **reopen** rebuilds a session when the DB record exists but tmux is empty.
- **Inspection** in [`internal/inspect`](internal/inspect): correlates SQLite, config, and live [`internal/tmux`](internal/tmux) (windows and panes per session via [`ListLiveSession`](internal/tmux/livesession.go)); classifies **healthy** / **stale** (DB row, tmux session gone) / **drifted** (session exists but pane counts or `pane_id` sets differ) / **orphan** tmux (prefix `session_prefix-…` and no `workspaces.tmux_session` match).
- **Target resolution** in [`internal/targets`](internal/targets) for `host`, `cluster`, and `project` (from YAML registries).
- **JSON output** ([`--json`](#json-output-and-scripting)) for doctor, inspect, `workspace list`/`inspect`, and repair subcommands — stable structs in [`internal/health/doctor_data.go`](internal/health/doctor_data.go) and [`internal/inspect/jsonout.go`](internal/inspect/jsonout.go), written via [`internal/app/jsonwriter.go`](internal/app/jsonwriter.go). Success prints **one** JSON value on stdout; failures use **stderr** and a non-zero exit (no JSON error envelope in this phase).
- **Bubble Tea cockpit shell:** `blackframe tui` renders home, workspace, template, and session/inspection views from existing backend reports. It can refresh, inspect, open/reopen, and resume through the app service layer. It does **not** embed terminal programs; tools still run in tmux.
- **CLI** (text default): `config validate`, `tmux inspect`, **doctor** (includes sqlite↔tmux **consistency** counts), plus:
  - `open workspace <template-id | workspace-id> [--target-type T] --target-id ID`
  - `workspace list`, `workspace inspect <id>` (full inspect text; same as `inspect workspace <id>`)
  - `inspect sessions` — all workspaces, pane **DB vs live** summary, **orphan** session names
  - `inspect workspace <id>` — detailed per-pane line-up
  - `repair workspace <id> --mark-stale` — only if tmux has **no** that session; records `stale_reason` (refuses if session still exists)
  - `repair workspace <id> --rebind-if-same-plan` — rewrites `pane_bindings` to live `pane_id` / window index when **per-window** pane **counts** match the current **template+target** plan; refuses if shape differs
  - `repair orphan-sessions --list` / `repair orphan-sessions --remove <exact-tmux-name>` — **remove** only for prefix-managed names **not** bound in SQLite, and only when the name appears in the current `--list` (kills the tmux session)
  - `resume workspace <id>`
- **Tests** for state, plan/split, naming, targets, and existing config/tmux parsers.
- **Template ingestion** (YAML, JSON, TOML, HCL) into a single **Template IR** ([`internal/templates`](internal/templates)), **canonical JSON in SQLite** (`templates` table), **`logical_id`** metadata (migration v4), explicit **resolution precedence** (workspace row → DB template row id → unique imported **logical IR id** → bundle `workspaces.yaml`), and CLI: `template validate|import|list|show|export` (JSON/YAML/TOML export from **normalized IR**, not source replay). `open workspace` / **`open template`** print how the name was resolved. Planning uses **[`BuildPlanFromIR`](internal/workspaces/plan.go)** only.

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

- Command palette, plugins, web UI, hook daemons, background polling, or embedded terminal emulation.
- [Ctrl-a](https://en.wikipedia.org/wiki/Control-a) is intentionally unused as an app prefix; keymap hints in config are not enforced here.

## Template IR and multi-format ingest

**Design law for templates:** many **ingest syntaxes**, one **internal model**, one **canonical stored form**, one **execution path**. Workspace planning must not branch on “was this YAML or HCL?”.

### Template IR

The normalized struct lives in [`internal/templates`](internal/templates) (`IR`, `WindowIR`, `PaneIR`). It carries template identity, label/description, sorted tags, **canonical `target_kinds`** (`host`, `cluster`, `project`), variables, windows, panes (tool, command override, `target_ref` / `target`, **canonical split** `right` / `bottom`, size, `cwd`, `env`), window focus, and optional metadata. Pane `env` values are expanded with the same `text/template` + `targets.Data` rules as commands when building the launch plan; keys that render empty are omitted so the process environment can supply defaults (see [`internal/workspaces/render.go`](internal/workspaces/render.go)). [`NormalizeIR`](internal/templates/normalize.go) applies interchange rules (aliases like `down` → `bottom`, `kubernetes` → `cluster`, default split for non-first panes, sorted deduped tags/kinds).

### Supported control file formats

Decoders in the same package read **only** files and emit IR:

| Extension / `--format` | Library |
|-------------------------|---------|
| `.yaml` / `.yml` | `gopkg.in/yaml.v3` |
| `.json` | `encoding/json` |
| `.toml` | `github.com/pelletier/go-toml/v2` |
| `.hcl` | `github.com/hashicorp/hcl/v2` + `gohcl` (declarative `window` / `pane` blocks) |

Standalone files use top-level `id`, `label`, `target_types` or `target_kinds`, `windows`, … Optional wrappers `template { ... }` or a single-element `templates: [...]` are accepted for import.

**Examples (ingest only, not a second execution model):** [`configs/examples/template-ingest/`](configs/examples/template-ingest/) — see that directory’s [`README.md`](configs/examples/template-ingest/README.md) for a full file index. Briefly: `host-debug-equiv.*` are semantically equivalent across YAML/JSON/TOML/HCL; `cluster-watch.yaml` is a small cluster sample; `k9s-kubectl-cp.yaml` is a cluster layout (k9s + `kubectl cp` + local/remote/rsync-ssh size watch; `BF__*` env documented there); `first-run-host-shell.json` is the minimal host template for bootstrap import tests.

### Canonical storage and interchange

Imported rows live in SQLite **`templates`** (migrations v3–v4 in [`internal/state/db.go`](internal/state/db.go)): primary **`id`** (UUID row id), **`logical_id`** (denormalized from the IR’s `id` for lookup — **not** a second execution model), **`name`** (label), **`source_format`**, optional **`source_path`**, **`schema_version`**, **`canonical_json`** (primary substrate; normalized wire JSON with sorted map keys as `k`/`v` arrays), timestamps, **`hash`** (SHA-256 of canonical JSON; **unique** — re-import with identical content updates the same row). Optional **`raw_source`** with **`--store-raw`**. v4 backfills **`logical_id`** from `json_extract(canonical_json, '$.id')` for existing rows.

### Template resolution precedence

When you pass a single string to `open workspace`, `open template`, `template show`, or `template export`, resolution is **explicit** and ordered as follows (implemented in [`internal/templates/resolution.go`](internal/templates/resolution.go); **workspace** tier is handled first in [`internal/workspaces/service.go`](internal/workspaces/service.go) before template resolution):

| Order | What it means | Typical identifier |
|------:|----------------|----------------------|
| 1 | Persisted **workspace** row in SQLite (`workspaces.id`) | e.g. `cluster-triage--cluster--homelab` |
| 2 | **Imported template row** primary key (`templates.id`) | UUID from `template import` |
| 3 | **Logical template id** — IR field `id` on **imported** rows (`templates.logical_id`) | e.g. `host-debug-equiv` when exactly one import matches |
| 4 | **Bundle** template id from `workspaces.yaml` | e.g. `cluster-triage` |

- **Tier 1** wins over all template tiers: if a workspace row exists with that id, template lookup is not used for `open`.
- **Tier 2 vs 3:** if the string equals a `templates.id` UUID, it is treated as a row id even if it accidentally collides with a logical id string (extremely unlikely for UUIDs).
- **Tier 3:** if **more than one** imported row shares the same `logical_id`, the command **fails** with an error that lists candidate **row ids** — fix data or use a row id.
- **Tier 3 vs 4:** if both an imported logical id and a bundle template id match the same string, the **imported** row wins (tiers 2–3 before 4).

Successful `open` / `reopen` lines are prefixed with a short **“Resolved: …”** message so operators see which tier matched.

### Ambiguity and collisions

- **Duplicate logical imports:** not auto-resolved; use `template list` and pick a **`templates.id`**.
- **Same string as workspace id and logical id:** **workspace** wins on `open` (tier 1). Template-only helpers (`template show`) do not read `workspaces`.

### Normalized export

`template export <ref> --format json|yaml|toml` resolves **`ref`** with the same precedence as `template show` (except **workspace** ids are not valid for export — use `template show` / workspace tools for those). Export emits the **current Template IR** in the requested encoding. It is **not** a byte-accurate reproduction of the original ingest file; re-import should yield **equivalent IR** (same fingerprint) for JSON/YAML paths we test.

### Commands

```sh
go run ./cmd/blackframe template validate configs/examples/template-ingest/host-debug-equiv.hcl
go run ./cmd/blackframe template validate configs/examples/template-ingest/k9s-kubectl-cp.yaml
go run ./cmd/blackframe template import configs/examples/template-ingest/host-debug-equiv.toml
go run ./cmd/blackframe template list   # columns: ROW ID + LOGICAL ID + …
go run ./cmd/blackframe template show host-debug-equiv --json   # logical id when unambiguous
go run ./cmd/blackframe template export host-debug-equiv --format yaml
go run ./cmd/blackframe open template host-debug-equiv --target-type host --target-id pi-k3s-0
# Same resolution rules: `open workspace host-debug-equiv …`
```

### How this differs from `workspaces.yaml`

`workspaces.yaml` remains the **declarative bundle** loaded with hosts/tools/clusters. Those templates are converted to the **same IR** via [`FromWorkspaceTemplate`](internal/templates/convert.go) before planning. **Imported** templates live in SQLite and can be addressed by **row id** or, when unambiguous, by **logical IR id**. Bundle templates are tier **4**. All execution uses **`canonical_json`** (imports) or bundle→IR conversion, then **`BuildPlanFromIR`**.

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
go run ./cmd/blackframe tui
```

### TUI cockpit

`blackframe tui` launches the first Bubble Tea cockpit shell. It is a control surface over the same truth models used by the CLI:

- **Home:** doctor/consistency counts, recent persisted workspaces, imported/bundle templates, stale/drift/orphan summary.
- **Workspaces:** persisted SQLite workspace rows with template, target, status, tmux session, timestamps, and inspect details.
- **Templates:** imported SQLite templates plus bundle templates from `workspaces.yaml`, showing source, target kinds, row id/logical id, tags, windows, and panes.
- **Sessions:** inspect-session consistency summary with healthy/stale/drifted workspaces and managed orphan tmux sessions.

Keys:

| Key | Action |
|-----|--------|
| `1` / `2` / `3` / `4` | Switch Home / Workspaces / Templates / Sessions |
| `Tab`, `Shift-Tab`, `h`, `l` | Cycle top-level views |
| `j`, `k` | Move selection |
| `Enter`, `i` | Inspect selected workspace/session |
| `r` | Refresh backend reports |
| `o` | Open/reopen selected workspace, or open selected template with the target picker |
| `m` | Manual target id fallback in the template target picker |
| `b` / `Left` | Back in the template target picker |
| `a` | Resume selected workspace |
| `?` | Toggle help |
| `q` | Close help or quit |

Template open target selection is intentionally narrow. Single-kind templates show known targets of that kind; multi-kind templates choose kind first, then target. Manual target id entry remains a fallback. All open/resume operations route through the existing workspace service; the TUI never constructs tmux commands.

Known-good first-run template path: validate/import `configs/examples/template-ingest/first-run-host-shell.json`, then open it for the example `gateway` host from `hosts.yaml`. This exercises template import and TUI target selection while only launching a shell pane.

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
| `template list --json` | JSON array of stored template rows (`id`, `logical_id`, `name`, `source_format`, `hash`, …) |
| `template show <ref> --json` | `{ "template": IR, "meta": { "resolution", "db_row_id", … } }` — `ref` follows template precedence (not workspace ids) |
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
