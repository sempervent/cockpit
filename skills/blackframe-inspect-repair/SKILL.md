---
name: blackframe-inspect-repair
description: Use when modifying blackframe consistency inspection, doctor data, stale/drift/orphan truth models, narrow repair commands, JSON/text reports, or internal/inspect and internal/health behavior.
---

# Blackframe Inspect And Repair

## Purpose

This skill covers the truth model for SQLite + config + tmux consistency, and the intentionally narrow repair operations that update state only when they can defend what happened.

## When To Use

Use this for `internal/inspect`, `internal/health`, repair CLI commands, JSON/text report shapes, stale/drift/orphan classification, or doctor consistency counts.

## Core Concepts

- Inspection correlates persisted workspace rows, pane bindings, live tmux sessions/panes, and config/template context.
- Healthy means SQLite bindings and live tmux line up.
- Stale means a workspace row points at a missing tmux session.
- Drifted means the session exists but pane ids/counts do not match stored bindings.
- Orphan tmux means a prefix-managed tmux session exists without a matching `workspaces.tmux_session`.
- Warnings are acceptable when a partial truth can still be reported.

## What Exists Today

- Engine and report building: `internal/inspect/build.go`.
- Classification types: `internal/inspect/types.go`.
- Evaluation helpers: `internal/inspect/eval.go`.
- Text reports: `internal/inspect/render.go`.
- JSON reports: `internal/inspect/jsonout.go`.
- Repair operations: `internal/inspect/repair.go`.
- Doctor data: `internal/health/doctor_data.go`.
- CLI wiring: `internal/app/inspect_repair_cmd.go`, `internal/app/doctor.go`.

Current repair operations:

- `repair workspace <id> --mark-stale`: refuses if tmux still has the session; records stale only when the session is gone.
- `repair workspace <id> --rebind-if-same-plan`: rewrites pane bindings only when the live per-window pane counts match the current template+target plan.
- `repair orphan-sessions --list`: lists app-managed tmux sessions not bound in SQLite.
- `repair orphan-sessions --remove <exact-session>`: kills only an exact prefix-managed orphan that still appears as orphan.

The TUI currently displays session inspection data and can inspect selected workspaces. It does not expose repair actions.

## Rules / Invariants

- Tell the truth; do not auto-heal recklessly.
- Refuse when a repair cannot prove safety.
- Do not delete or mutate tmux sessions unless they are clearly app-managed and selected by exact name.
- Do not hide drift by silently rewriting state.
- Do not capture arbitrary pane contents for normal inspection.
- Keep tmux listing/parsing in `internal/tmux`.
- Keep repair policy in `internal/inspect`, not UI.

## Common Pitfalls

- Treating DB status alone as truth when tmux says otherwise.
- Marking stale while the session still exists.
- Rebinding when pane counts differ.
- Removing sessions by fuzzy prefix matching.
- Turning warnings into fatal errors when partial reporting is more useful.
- Updating JSON output shapes casually; they are script-facing.

## Safe Extension Points

- Add new consistency classes only if reports, JSON, docs, and tests all reflect the semantics.
- Add repair actions only when their refusal cases are clear and testable.
- Add doctor counts by deriving from inspect data rather than inventing a parallel model.
- Add TUI repair later through app/service actions, not direct UI mutation.

## Validation / Test Expectations

- Run `go test ./internal/inspect ./internal/health ./internal/app`.
- Add focused tests for stale, drifted, orphan, and refusal behavior.
- Test JSON report mapping when changing report structs.
- Use live tmux only for narrow integration tests; parser/evaluator behavior should be unit-testable.

## Related Files And Packages

- `internal/inspect/types.go`
- `internal/inspect/build.go`
- `internal/inspect/eval.go`
- `internal/inspect/repair.go`
- `internal/inspect/jsonout.go`
- `internal/health/doctor_data.go`
- `internal/app/inspect_repair_cmd.go`
- `internal/tmux/livesession.go`

