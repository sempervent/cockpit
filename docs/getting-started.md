# Getting Started

Blackframe is a tmux-backed Go TUI for homelab workspaces. It uses tmux as the execution and persistence layer, stores runtime state in SQLite, and reads declarative YAML config from `configs/examples` by default.

## Requirements

- Go 1.22+
- tmux on `PATH` for workspace open/resume flows
- `just` for the project command aliases
- macOS or Linux

Optional tools such as `k9s`, `kubectl`, `ssh`, `btop`, `lazydocker`, and editors are only needed when you open templates that launch them.

## First Run

From the repository root:

```sh
just test
just build
./blackframe config validate
./blackframe doctor
```

The example config directory is `configs/examples`. Unless you set `BLACKFRAME_CONFIG_DIR` or pass `-C`, blackframe uses that directory when run from the repo root. Runtime state defaults to `~/.local/share/blackframe/state.db`, as configured by `configs/examples/config.yaml`.

## Project Commands

Use `just` recipes instead of spelling out Go toolchain commands in day-to-day work:

| Command | Purpose |
|---------|---------|
| `just test` | Run the unit test suite. |
| `just build` | Build `./blackframe`. |
| `just ci` | Run vet, tests, and a binary build check. |
| `just demo` | Launch the Bubble Tea cockpit with the default config. |
| `just validate` | Run the fast local validation path. |

## Start the Cockpit

```sh
just demo
```

The TUI is a control surface over the same services used by the CLI. It can inspect persisted workspaces, list imported and bundled templates, show session consistency, and open or resume workspaces through tmux. It does not embed terminal programs in-process.

Useful keys:

| Key | Action |
|-----|--------|
| `1` / `2` / `3` / `4` | Switch Home / Workspaces / Templates / Sessions |
| `j` / `k` | Move selection |
| `Enter` or `i` | Inspect selected item |
| `o` | Open or reopen selected workspace/template |
| `a` | Resume selected workspace |
| `r` | Refresh reports |
| `?` | Toggle help |
| `q` | Quit or close help |

## Validate and Inspect

After building, use the binary for operator commands:

```sh
./blackframe config validate
./blackframe doctor
./blackframe inspect sessions
./blackframe workspace list
```

Most inspection commands also accept `--json` for scripting:

```sh
./blackframe doctor --json
./blackframe inspect sessions --json
./blackframe workspace list --json
```

## Open a Workspace

Blackframe opens tools inside app-managed tmux sessions named from the configured session prefix and workspace id, for example `blackframe-host-debug--host--pi-k3s-0`.

Example host workspace:

```sh
./blackframe open workspace host-debug --target-type host --target-id pi-k3s-0
```

Example cluster workspace:

```sh
./blackframe open workspace cluster-triage --target-type cluster --target-id homelab
```

Example project workspace:

```sh
./blackframe open workspace project-coding --target-type project --target-id onnx-grafana
```

Before using the project example, update the matching project path in `configs/examples/projects.yaml` so it points at a real directory on your machine.

## Import a Template

Template ingest supports YAML, JSON, TOML, and HCL, but all formats normalize into one Template IR before planning.

```sh
./blackframe template validate configs/examples/template-ingest/first-run-host-shell.json
./blackframe template import configs/examples/template-ingest/first-run-host-shell.json
./blackframe template list
./blackframe open template first-run-host-shell --target-type host --target-id gateway
```

The `first-run-host-shell` example is a low-risk smoke test because it launches a shell pane for the sample `gateway` host.

## Resume and Repair

Use `resume` when the tmux session still exists:

```sh
./blackframe resume workspace <workspace-id>
```

Use inspection before repair:

```sh
./blackframe inspect workspace <workspace-id>
./blackframe repair workspace <workspace-id> --mark-stale
./blackframe repair workspace <workspace-id> --rebind-if-same-plan
./blackframe repair orphan-sessions --list
```

Repair commands are conservative. They operate only on app-managed sessions and refuse changes when the live tmux state does not match the expected shape.

## Configuration

The default config set lives in `configs/examples`:

- `config.yaml`
- `hosts.yaml`
- `clusters.yaml`
- `projects.yaml`
- `tools.yaml`
- `workspaces.yaml`

To use another config directory:

```sh
BLACKFRAME_CONFIG_DIR=/path/to/config ./blackframe doctor
./blackframe -C /path/to/config config validate
```

Keep runtime state out of config files. Workspace records, pane bindings, recent items, and imported templates belong in SQLite.
