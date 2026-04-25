---
name: blackframe-bootstrap
description: Start here for blackframe contributor work. Use for understanding the tmux-backed architecture, current implemented CLI/TUI surface, local bootstrap commands, package boundaries, and which focused blackframe skill to read next.
---

# Blackframe Bootstrap

## Purpose

This is the entry skill for coding agents working in `blackframe`. It gives the current architecture, implemented surface, and routing to the more focused skills.

## When To Use

Use this when you start any non-trivial task in the repository, when you are unsure where logic belongs, or when a change crosses package boundaries.

## Core Concepts

- `blackframe` is a tmux-backed Go TUI homelab cockpit.
- The Bubble Tea app is an outer control shell. Real terminal tools run in tmux.
- Runtime state is SQLite. Declarative config is loaded from YAML files under a config directory.
- The app models workspaces, templates, targets, tmux bindings, inspection, and repair explicitly.

## What Exists Today

- CLI entrypoint: `cmd/blackframe/main.go`.
- TUI entrypoint: `blackframe tui`.
- TUI implementation: `internal/ui`.
- UI facade: `internal/app.TUIService`.
- Config loading/validation: `internal/config`.
- Runtime state: `internal/state`.
- Template IR/import/export/resolution: `internal/templates`.
- Workspace planning/open/resume: `internal/workspaces`.
- Target lookup: `internal/targets`.
- tmux adapter: `internal/tmux`.
- Consistency inspection and repair: `internal/inspect`.
- Doctor/health data: `internal/health`.

Current TUI screens are Home, Workspaces, Templates, Sessions, and Help. Current TUI actions are refresh, inspect, workspace open/resume, and template open with a narrow target picker backed by known target registries. There is no command palette, no TUI repair action, no background polling, and no embedded terminal rendering.

## Rules / Invariants

- tmux is the execution substrate.
- Do not build terminal emulation or embedded PTY views.
- Do not call `exec.Command("tmux", ...)` outside `internal/tmux`.
- Keep UI thin: presentation and dispatch only.
- Keep workspace planning and execution in `internal/workspaces`.
- Keep template parsing/normalization/resolution in `internal/templates`.
- Keep repair decisions in `internal/inspect`.
- Surface ambiguity. Do not hide it behind guessed behavior.

## Bootstrap Commands

From the repo root:

```sh
go test ./...
go run ./cmd/blackframe config validate
go run ./cmd/blackframe doctor
go run ./cmd/blackframe workspace list
go run ./cmd/blackframe inspect sessions
go run ./cmd/blackframe tui
```

Use `-C` or `BLACKFRAME_CONFIG_DIR` when testing against a non-default config directory.

## Known-Good First-Run Template Flow

Use this path when validating template import and the TUI target picker without depending on `ssh`, `btop`, `k9s`, or project paths:

```sh
go run ./cmd/blackframe template validate configs/examples/template-ingest/first-run-host-shell.json
go run ./cmd/blackframe template import configs/examples/template-ingest/first-run-host-shell.json
go run ./cmd/blackframe open template first-run-host-shell --target-type host --target-id gateway
go run ./cmd/blackframe tui
```

In the TUI: open the Templates tab, select `First-run host shell` or `first-run-host-shell`, press `o`, choose the known `gateway` host target, and confirm. The template opens through the existing workspace service; the UI does not build tmux commands.

## Common Pitfalls

- Putting tmux command construction in UI, app command handlers, or workspace code instead of the tmux adapter.
- Reimplementing template resolution in a CLI or UI path.
- Treating raw imported template source as executable semantics.
- Making `resume` recreate sessions. It currently does not.
- Adding UI state that becomes the source of truth instead of SQLite/config/tmux inspection.

## Safe Extension Points

- Add app-layer facades in `internal/app` when UI or CLI needs a clean service boundary.
- Add package tests near the package whose behavior changes.
- Add CLI cases in `cmd/blackframe/main.go` only after the package behavior exists.
- Add documentation only for behavior that is implemented.

## Validation / Test Expectations

- Run `go test ./...` for most changes.
- For config/template changes, include focused tests in `internal/config` or `internal/templates`.
- For tmux parsing or inspect changes, test parser/evaluator logic without requiring a fragile live tmux unless the change is explicitly integration-level.
- For TUI changes, prefer deterministic model/update/helper tests over terminal snapshots.

## Related Skills

- Template import/export or resolution: `blackframe-templates`.
- Workspace open/resume/planning: `blackframe-workspaces`.
- Doctor/inspect/repair: `blackframe-inspect-repair`.
- Bubble Tea shell and UI facade: `blackframe-ui`.
