---
name: blackframe-ui
description: Use when modifying the implemented Bubble Tea cockpit in internal/ui, TUI-facing internal/app.TUIService wiring, TUI refresh/inspect/open/resume actions, or UI rendering of current backend reports.
---

# Blackframe UI

## Purpose

This skill covers the implemented Bubble Tea cockpit. The TUI is a thin control surface over existing app services and reports, not a terminal emulator or execution engine.

## When To Use

Use this for changes in `internal/ui`, `internal/app.TUIService`, the `blackframe tui` command, TUI key handling, TUI view models, or TUI dispatch of existing actions.

## Core Concepts

- `blackframe tui` starts the Bubble Tea program from `cmd/blackframe/main.go`.
- `internal/ui` owns presentation, selection state, key handling, narrow modal flow, and rendering.
- `internal/app.TUIService` is the facade between the TUI and backend packages.
- The TUI renders existing truth: doctor data, persisted workspaces, normalized templates, and inspect session reports.
- Mutating actions dispatch to existing workspace service methods.

## What Exists Today

Current screens:

- Home: doctor/consistency counts, recent workspaces, templates, and session summary.
- Workspaces: persisted workspace list and selected workspace detail.
- Templates: imported SQLite templates and bundle templates, with normalized details.
- Sessions: inspect-session consistency summary, workspace classes, and orphan sessions.
- Help overlay.

Current actions:

- Refresh all backend data manually with `r`.
- Inspect selected workspace/session with `Enter` or `i`.
- Open/reopen selected workspace with `o`.
- Resume selected workspace with `a`.
- Open selected template with `o` through a narrow target picker. Single-kind templates show known targets of that kind. Multi-kind templates choose kind first, then target. Manual target id entry is a fallback, not the main path.

Current navigation:

- `1`/`2`/`3`/`4` switch views.
- `Tab`, `Shift-Tab`, `h`, `l` cycle views.
- `j`/`k` or arrows move list selection.
- `?` toggles help.
- `q` closes help or quits.
- In the target picker: `Enter` confirms, `j`/`k` moves, `b`/left backs up, `m` enters manual target id mode, and `Esc`/`q` cancels.

Explicit deferrals:

- No command palette yet.
- No repair actions in the TUI yet.
- No background polling.
- No broad target browser/editor.
- No embedded PTY, terminal rendering, or in-process terminal tools.

## Rules / Invariants

- UI remains thin and action-driven.
- No tmux calls in `internal/ui`.
- No duplicated workspace planner logic in UI.
- No duplicated template resolution logic in UI.
- No direct SQLite writes from UI.
- No repair policy in UI.
- Refresh reads through `TUIService`; actions dispatch through `TUIService`.
- Target picker options come from `TUIService` shaped target registry data.
- Manual refresh is the current model; do not add background polling casually.

## Common Pitfalls

- Making `Update()` perform backend planning or repair decisions.
- Rebuilding report models in UI instead of extending `TUIService` or existing report builders.
- Adding terminal preview panes or PTY widgets.
- Treating UI selection state as runtime truth.
- Adding keybindings that collide with tmux prefix assumptions.
- Documenting deferred features as available.

## Safe Extension Points

- Add display-only projection fields to `app.TUISnapshot` or `app.TUITemplate`.
- Add small app facade methods when the UI needs an existing backend action.
- Add modal prompts only for narrow arguments that existing services already understand.
- Add deterministic model/update/helper tests in `internal/ui`.
- Extend target selection by reading target registries through app/service code, not by inventing UI-side target truth.

## Validation / Test Expectations

- Run `go test ./internal/ui ./internal/app`.
- Run `go test ./...` before finishing cross-package UI work.
- Test key transitions, cursor clamping, picker flow, manual fallback, and action dispatch with fake backends.
- Manual smoke test when terminal behavior changes: `go run ./cmd/blackframe tui`, switch views, refresh, inspect, open/resume if safe, quit cleanly.

## Related Files And Packages

- `cmd/blackframe/main.go`
- `internal/app/tui_data.go`
- `internal/ui/model.go`
- `internal/ui/update.go`
- `internal/ui/view.go`
- `internal/ui/selectors.go`
- `internal/ui/keymap.go`
- `internal/ui/theme.go`
- `internal/ui/update_test.go`
- `internal/health`
- `internal/inspect`
- `internal/workspaces`
