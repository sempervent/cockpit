# blackframe-bootstrap

## 1. Purpose

Orient a coding agent to **blackframe** (binary name; repo folder may be `cockpit`): what it is, where logic must live, how to run it locally, and **which focused skill to open next** so you do not cross-wire layers.

## 2. When to use this skill

- First touch on the repo, or any task where package boundaries are unclear.
- Before adding CLI, state, templates, workspaces, inspect, or UI.
- When you are about to `exec.Command("tmux", ...)` outside `internal/tmux` — stop and read this + **blackframe-workspaces**.

## 3. Core concepts

- **blackframe** = tmux-backed homelab **workspace orchestrator**: YAML/config + SQLite + **tmux** to run real CLIs (`k9s`, `ssh`, shells, etc.) in panes.
- **Design law:** **tmux is the execution substrate.** The Go binary is a control plane, not a terminal emulator for nested full-screen TUIs.
- **Layers (intent from AGENTS.md):** config loads → state persists → workspaces plan/apply → **only** `internal/tmux` talks to tmux → optional Bubble Tea UI stays thin over app/services.

## 4. What exists today

- **Entry:** `cmd/blackframe/main.go` — CLI router (no monolithic Cobra tree; explicit `switch`).
- **Config:** `internal/config` + `pkg/models` — directory of YAML (`config.yaml`, `hosts.yaml`, `clusters.yaml`, `projects.yaml`, `tools.yaml`, `workspaces.yaml`).
- **State:** `internal/state` — SQLite migrations v1–v4; `workspaces`, `pane_bindings`, `workspace_events`, **`templates`** (imported template IR + `logical_id`).
- **Templates:** `internal/templates` — Template IR, decoders (YAML/JSON/TOML/HCL), resolution, import/export.
- **Execution:** `internal/workspaces` — `Service`, `BuildPlanFromIR`, `ApplyPlan` → `internal/tmux.Client`.
- **Targets:** `internal/targets` — resolve host/cluster/project from bundle for command rendering.
- **Inspect / health:** `internal/inspect`, `internal/health` — correlate DB + live tmux; `doctor` CLI.
- **App glue:** `internal/app` — `OpenStateFromConfigDir`, workspace/template/repair commands, JSON writers.
- **UI (early):** `internal/ui` — Bubble Tea shell over `app.TUISnapshot` / inspect views; **not** the primary product surface yet.
- **`internal/actions`:** listed in AGENTS.md; **not present** in repo yet — do not invent it without an explicit task.

**Useful CLI today:** `config validate`, `doctor`, `tmux inspect`, `open workspace|template …`, `workspace list|inspect`, `resume workspace`, `inspect sessions|workspace`, `repair workspace|orphan-sessions`, `template validate|import|list|show|export`.

Default config dir: `configs/examples` or `BLACKFRAME_CONFIG_DIR` / `-C`.

## 5. Rules / invariants

- **No tmux** outside `internal/tmux` (no scattered `exec.Command("tmux", …)`).
- **No terminal emulation** (no embedding arbitrary PTY TUIs in-process for this phase).
- **One Template IR → one planner → one apply path** (`BuildPlanFromIR` + `ApplyPlan`); see **blackframe-templates**.
- **UI thin:** Bubble Tea models fetch/render; orchestration stays in workspaces/state/app — see **blackframe-ui**.
- **Truth over cosmetics** for inspect/repair — see **blackframe-inspect-repair**.

## 6. Common pitfalls

- Planning or splitting from raw YAML decode structs in the UI or CLI — use **Template IR** and `workspaces.BuildPlanFromIR`.
- “Quick fix” tmux in `internal/app` or `internal/ui` — forbidden; use `tmux.Client`.
- Treating README/SPEC wishlists as implemented features — verify in code (`go test ./...`, grep packages).

## 7. Safe extension points

- New **CLI subcommands** in `cmd/blackframe` + thin handlers in `internal/app`.
- New **config files** / fields with validation in `internal/config` + `pkg/models`.
- New **migrations** in `internal/state/db.go` with small, explicit SQL.
- New **template ingest** format: decoder in `internal/templates`, tests, no planner forks.

## 8. Validation / test expectations

After non-trivial changes: `go test ./...` and `go vet ./...`. Template/workspace changes should add or extend tests under `internal/templates`, `internal/workspaces`, `internal/state`, or `internal/inspect` as appropriate.

## 9. Related files and packages

| Area | Path |
|------|------|
| Agent constitution | `AGENTS.md` |
| Product spec | `SPEC.md` |
| Operator README | `README.md` |
| Skill router | `AGENT_SKILLS.md` (repo root) |
| Templates skill | `skills/blackframe-templates/SKILL.md` |
| Workspaces skill | `skills/blackframe-workspaces/SKILL.md` |
| Inspect/repair skill | `skills/blackframe-inspect-repair/SKILL.md` |
| UI skill | `skills/blackframe-ui/SKILL.md` |

**Choose next skill:** template import/export / IR / CLI `template *` → **blackframe-templates**. Open/resume/plan/tmux layout → **blackframe-workspaces**. Doctor/inspect/repair/stale/drift → **blackframe-inspect-repair**. Bubble Tea / cockpit views → **blackframe-ui**.
