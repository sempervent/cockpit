---
name: blackframe-workspaces
description: Use when modifying blackframe workspace state, target resolution, planning, open/reopen/resume flows, tmux launch integration through the adapter, or execution behavior in internal/workspaces and related state code.
---

# Blackframe Workspaces

## Purpose

This skill covers workspace execution: resolving template+target intent, building a launch plan, applying it through the tmux adapter, and persisting ownership in SQLite.

## When To Use

Use this for changes in `internal/workspaces`, workspace state tables, target-aware open/resume flows, or behavior behind `open workspace`, `open template`, and `resume workspace`.

## Core Concepts

- A workspace is a persisted operator context: template id, target type/id, tmux session name, status, timestamps, and pane bindings.
- Workspace id is not template id. Current ids are slug-like `template--targetType--targetId`, with numeric suffixes on collision.
- tmux session name is derived from configured prefix plus workspace id, using the current `SessionName` helper.
- Pane ownership is recorded in `pane_bindings`; do not infer ownership from titles or screen contents.
- Targets resolve through `internal/targets` from the loaded config bundle.

## What Exists Today

- Workspace service: `internal/workspaces/service.go`.
- Planning: `plan.go`, `render.go`.
- tmux application: `apply.go`.
- Naming: `naming.go`.
- Runtime rows: `internal/state/workspaces.go`, `internal/state/types.go`.
- Target registry lookup: `internal/targets`.

`OpenByName` first checks whether the name is a persisted workspace id. If so, it resumes when tmux exists or reopens when the session is missing. If not, it resolves the name as a template reference and opens a new or existing template+target workspace.

`RunOpenTemplate` uses the same behavior as `RunOpenWorkspace`; both route to `OpenByName`.

`ResumeWorkspace` only checks for the stored tmux session, updates `last_attached_at` when present, and marks stale if missing. It does not rebuild tmux.

## Rules / Invariants

- Execution belongs in `internal/workspaces` and `internal/tmux`.
- tmux command construction belongs only in `internal/tmux`.
- Workspace planning consumes Template IR, not raw source formats.
- Persist pane bindings after launching; runtime state is part of the contract.
- Do not mutate unrelated user tmux sessions.
- Do not assume tmux state matches SQLite. Inspect before repair when consistency matters.
- Keep open/reopen/resume semantics distinct.

## Repair / Reopen Boundaries

- Reopen is an `open` behavior for a persisted workspace whose tmux session is missing.
- Resume does not recreate sessions.
- Inspect repair lives in `internal/inspect`.
- Rebind repair rewrites pane target ids only when the live session shape matches the current plan.
- Mark-stale repair records truth only when tmux confirms the session is gone.

## Common Pitfalls

- Duplicating template resolution in workspace code beyond the existing `templates.ResolveTemplateIR` path.
- Making UI or CLI handlers build launch plans directly.
- Treating target ids as free strings after planning begins; resolve them against config.
- Forgetting to clean or recreate pane bindings on reopen.
- Adding shell string interpolation where structured command assembly already exists.

## Safe Extension Points

- Extend `BuildPlanFromIR` when the template IR gains execution-relevant fields.
- Extend `targets` when adding a new target kind, then validate it through workspace planning.
- Add state columns through explicit migrations and small accessors.
- Add app-layer wrappers in `internal/app` when CLI/TUI needs a clean entrypoint.

## Validation / Test Expectations

- Run `go test ./internal/workspaces ./internal/state ./internal/targets`.
- Run `go test ./...` before finishing cross-package execution changes.
- Add tests for naming, target validation, plan shape, and persisted state transitions.
- Live tmux integration should be conservative and scoped to app-managed sessions.

## Related Files And Packages

- `internal/workspaces/service.go`
- `internal/workspaces/plan.go`
- `internal/workspaces/apply.go`
- `internal/workspaces/naming.go`
- `internal/state/workspaces.go`
- `internal/state/types.go`
- `internal/targets/resolve.go`
- `internal/tmux/*`
- `internal/app/workspace_cmd.go`

