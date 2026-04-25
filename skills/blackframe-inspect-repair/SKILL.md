# blackframe-inspect-repair

## 1. Purpose

Keep the **truth model** honest: what SQLite says, what tmux actually has, and what repair is allowed to do **without** lying or auto-healing dangerously. For agents touching `internal/inspect`, `internal/health`, doctor output, or repair CLI.

## 2. When to use this skill

- Changing `inspect sessions|workspace`, `repair workspace`, `repair orphan-sessions`, or `doctor`.
- Classifying healthy / stale / drifted / orphan.
- Correlating `pane_bindings` with live `tmux` pane ids (`ListLiveSession`, `FlatPanesInSessionOrder`).

## 3. Core concepts

- **Stale (workspace row):** DB references a `tmux_session` that **does not exist** on the server (`HasSession` false). May be marked via `resume` or repair `--mark-stale` with a reason.
- **Drifted:** Session **exists** but pane **counts** or **pane_id sets** do not match what SQLite/bindings expect (manual splits, killed panes, etc.).
- **Orphan (tmux):** Session name matches **managed prefix pattern** (`session_prefix` + `-` + suffix) but **no** `workspaces.tmux_session` references it — not auto-deleted.
- **Rebind (`--rebind-if-same-plan`):** Only when live layout **per-window pane counts** match the **current** `BuildPlanFromIR` for stored `template_id` + target — updates **SQLite** `pane_bindings` to new tmux ids; **does not** recreate layout in tmux.
- **Mark stale:** Refuses if tmux session **still exists** — avoids recording a false “gone” state.
- **Orphan remove:** Only removes a session name that appeared in **`orphan-sessions --list`** (explicit operator step).
- **Doctor:** Loads config, state DB path, tmux availability, and **consistency-style counts** (see `internal/health`).

## 4. What exists today

- **`internal/inspect`:** `Engine`, `build.go`, `eval.go`, `repair.go` (`TryRebindIfSameShape`, mark stale), `render.go`, `jsonout.go`, tests.
- **`internal/health`:** `doctor_data.go`, `health.go` — JSON-friendly doctor payload.
- **`internal/tmux`:** `livesession.go` — structured live session for correlation (inspect uses this; repair uses plan shape + live listing).
- **CLI:** `cmd/blackframe` + `internal/app` — inspect/repair subcommands, `--json` on supported paths.

**Repair reopen path** uses `templates.ResolveTemplateIR` + `BuildPlanFromIR` so **imported** templates participate in rebind/reopen same as bundle.

## 5. Rules / invariants

- **Refuse** when facts do not match assumptions (e.g. rebind if pane counts differ; mark stale if session still there).
- **Do not** silently kill tmux sessions except through **explicit** orphan remove with list guardrails.
- **Do not** scrape pane **content** for truth — use **pane ids**, counts, and stored bindings.
- **Inspect** should stay explainable in text and JSON (`jsonout.go` structs).

## 6. Common pitfalls

- Broadening rebind to “fix any drift” — current contract is **narrow** and count-based.
- Writing repair that calls tmux outside `internal/tmux` or that mutates unrelated user sessions.
- Treating doctor JSON as optional afterthought — scripts may depend on stable field names; change with care.

## 7. Safe extension points

- New **inspect classifications** or JSON fields with tests and README table updates.
- **Stricter repair** gates (more checks) preferred over looser auto-fix.
- Additional **consistency metrics** in doctor with clear degraded semantics.

## 8. Validation / test expectations

- `go test ./internal/inspect/...`, `./internal/health/...`.
- When changing repair rules: extend `repair_test.go` / inspect tests; verify refusal paths.

## 9. Related files and packages

| Role | Path |
|------|------|
| Inspect engine | `internal/inspect/build.go`, `eval.go`, `repair.go` |
| JSON shapes | `internal/inspect/jsonout.go` |
| Doctor | `internal/health/doctor_data.go`, `internal/app/doctor.go` |
| Live tmux shape | `internal/tmux/livesession.go` |
| Plan for rebind | `internal/workspaces/plan.go` |

**Prerequisite:** [../blackframe-bootstrap/SKILL.md](../blackframe-bootstrap/SKILL.md). Pair with [../blackframe-workspaces/SKILL.md](../blackframe-workspaces/SKILL.md) when repair depends on plan shape or template resolution.
