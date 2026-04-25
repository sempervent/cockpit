# blackframe-workspaces

## 1. Purpose

Describe how **workspaces** are created, persisted, **planned**, and **applied via tmux**, and where execution logic is allowed. This is the skill for `internal/workspaces`, workspace-related `internal/state`, **`internal/tmux`** usage from orchestration, and target resolution for launch.

## 2. When to use this skill

- Changing `open workspace`, `open template`, `resume`, layout, session naming, or workspace rows.
- Editing `BuildPlan`, `BuildPlanFromIR`, `ApplyPlan`, `RepairSamePlan`, `Service`.
- Adding tmux **operations** — implement in `internal/tmux`, call from workspaces (not from UI).

## 3. Core concepts

- **Workspace (runtime):** SQLite row: id, human name, **`template_id`** (logical template id from IR **or** historical id), `target_type` / `target_id`, **`tmux_session`**, status, timestamps, inspect/repair columns (v2).
- **Workspace id vs template id:** Persisted workspace id is a **slug** `BuildBaseWorkspaceID(templateID, targetType, targetID)` with collision suffixes; **template_id** on the row is the **template key used for replanning** (bundle id or IR `id` / import semantics — see templates skill). **tmux session name:** `SessionName(prefix, workspaceID)` = `{session_prefix}-{workspace-id}` (no raw colons in workspace id — tmux parsing).
- **Open flow:** `Service.OpenByName` — if name matches **`workspaces.id`**, resume/reopen path; else **`ResolveTemplateIR`** then `openNewFromTemplate` or reopen. Output prefixes **`Resolved:`** lines (workspace vs template resolution).
- **Plan:** `BuildPlanFromIR` expands IR → `LaunchPlan` (windows, `PaneStep` with rendered shell command, tmux split enum). **`BuildPlan`** (bundle template) converts YAML template → IR then delegates — do not duplicate split/tool logic.
- **Apply:** `ApplyPlan(ctx, tmux.Client, plan)` — creates session/windows/splits; **only** `internal/tmux` executes tmux.
- **Targets:** `internal/targets` — `FromBundle`, `ParseKind`, `InferTargetKinds`, `Data` for `text/template` rendering of tool commands.
- **Reopen:** If DB row exists but session missing, rebuild layout from **current** template+target plan (`RepairSamePlan` = kill session if present + `ApplyPlan`). **Resume** does **not** recreate tmux — only touches attach metadata / stale status.

## 4. What exists today

- **`internal/workspaces`:** `service.go`, `plan.go`, `apply.go`, `render.go` (`RenderPaneCommand`, `FindTemplate` for bundle-only helpers), `naming.go`, tests.
- **`internal/tmux`:** `client.go`, `launch_ops.go`, `parser.go`, `livesession.go`, types — **sole** tmux command surface.
- **`internal/state`:** `workspaces.go`, migrations — `workspaces`, `pane_bindings`, `workspace_events`; unique `(template_id, target_type, target_id)`.
- **CLI:** `internal/app` — `RunOpenWorkspace`, `RunOpenTemplate` (same resolution), workspace list/inspect, resume.

## 5. Rules / invariants

- **All tmux mutation and discovery** used by workspace flows go through **`tmux.Client`** (or package-level funcs that only take `*tmux.Client`).
- **Planner** consumes **Template IR** (`BuildPlanFromIR`), not raw multi-format structs.
- **Do not** embed workspace open logic in Bubble Tea update loops — call services from `internal/app` or a thin backend interface.
- **Repair semantics** that change layout vs bindings: see **blackframe-inspect-repair**; workspaces implements **reopen** and **ApplyPlan** truth.

## 6. Common pitfalls

- Calling `tmux` from `cmd`, `internal/app`, or `internal/ui`.
- Diverging plan paths for “imported” vs “YAML” templates — must converge on IR + `BuildPlanFromIR`.
- Assuming `resume` recreates sessions — it does not; use `open`.

## 7. Safe extension points

- New **split directions** or layout options: extend `plan.go` + tmux adapter + clear errors for unsupported values.
- New **target kinds:** `internal/targets` + config + validation + template `target_kinds`.
- **Workspace events** / extra metadata: `workspace_events` + `state` helpers.

## 8. Validation / test expectations

- `go test ./internal/workspaces/...`, `./internal/tmux/...`, `./internal/targets/...`.
- Plan tests for splits, env prefix on panes, IR equivalence (`templates_ir_test.go`).

## 9. Related files and packages

| Role | Path |
|------|------|
| Orchestration | `internal/workspaces/service.go`, `apply.go`, `plan.go` |
| tmux adapter | `internal/tmux/*` |
| SQLite workspaces | `internal/state/workspaces.go`, `db.go` |
| Targets | `internal/targets/resolve.go` |
| Template resolution | `internal/templates/resolution.go` (called before plan) |

**Prerequisite:** [../blackframe-bootstrap/SKILL.md](../blackframe-bootstrap/SKILL.md). Pair with [../blackframe-templates/SKILL.md](../blackframe-templates/SKILL.md) when changing how `template_id` or template refs resolve.
