# blackframe-ui

## 1. Purpose

Constrain **Bubble Tea** work so the TUI remains a **thin, keyboard-driven shell** over existing services and inspect data — not a second workspace engine and not a tmux client.

## 2. When to use this skill

- Editing `internal/ui/*`, keymaps, views, or `internal/app` types used **only** for TUI snapshots (`TUISnapshot`, backend loading).
- Adding cockpit screens that list workspaces/templates/sessions.

## 3. Core concepts

- **Intended shape:** Bubble Tea **Model** (`internal/ui/model.go`) drives views; **Backend** interface (implemented in `internal/app`) supplies data (e.g. snapshot + inspect) so the UI does not import SQLite or tmux directly.
- **Thin UI:** `Update`/`View` orchestrate display and keys; **no** workspace open/plan/tmux logic inside `internal/ui` — delegate to app/service calls.
- **TUI as shell:** Full-screen tools (`k9s`, `nvim`, …) run **in tmux panes**, not rendered inside custom widgets.
- **JSON / report builders** (`internal/inspect/jsonout.go`, `internal/health/doctor_data.go`, `internal/app/jsonwriter.go`) are the pattern for machine-readable output that a richer UI can reuse later.

## 4. What exists today

- **`internal/ui`:** `model.go`, `update.go`, `keymap.go`, `types.go` — home/help/prompt flows, cursors for workspace/template/session lists, `lastInspect` from inspect package.
- **`internal/app`:** `NewTUIService`, snapshot assembly for UI — check current `internal/app` for TUI entry (`NewApp` in ui uses `app.NewTUIService(configDir)`).
- **Primary operator surface (current phase):** still the **CLI** in `cmd/blackframe`; TUI is early scaffolding.

## 5. Rules / invariants

- **No `internal/tmux` imports** from `internal/ui`.
- **No duplicated planner** (`BuildPlanFromIR`) or template resolution in the UI — call app/backend.
- **No terminal emulation** for arbitrary subprocess TUIs inside Bubble Tea.
- **Ctrl-a** is off-limits as an app prefix (tmux collision); respect existing keymap direction in `keymap.go` / AGENTS.md hints.

## 6. Common pitfalls

- Fat `Update` handlers that parse config or open DB — push to `internal/app` or services.
- New views that bypass inspect types and re-implement consistency logic.
- Blocking the event loop on long tmux or network calls — use `tea.Cmd` patterns.

## 7. Safe extension points

- New **read-only views** fed by existing JSON structs or small snapshot extensions.
- **Keymap** tables wired to backend actions (when `internal/actions` exists, route through it).
- **Loading/error** UX around existing backend methods.

## 8. Validation / test expectations

- UI package tests if/when added; at minimum `go test ./...` after UI changes must pass.
- Manual smoke: `internal/ui.NewApp` path if exposed via a command (verify entry in `cmd` / `app` before documenting).

## 9. Related files and packages

| Role | Path |
|------|------|
| Bubble Tea model | `internal/ui/model.go`, `update.go` |
| Keys / views | `internal/ui/keymap.go`, `types.go` |
| Backend / snapshot | `internal/app` (TUI service constructors) |
| Data for inspect pane | `internal/inspect` types consumed by UI |

**Prerequisite:** [../blackframe-bootstrap/SKILL.md](../blackframe-bootstrap/SKILL.md). For data semantics: [../blackframe-workspaces/SKILL.md](../blackframe-workspaces/SKILL.md), [../blackframe-inspect-repair/SKILL.md](../blackframe-inspect-repair/SKILL.md).

## Deferred (do not document as shipped)

- Embedded PTY terminals, full command palette productization, plugin marketplace, heavy forms, remappable keymaps **enforced** beyond hints — align with AGENTS.md phase guidance.
