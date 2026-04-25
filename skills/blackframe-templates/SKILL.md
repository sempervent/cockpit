# blackframe-templates

## 1. Purpose

Keep **template ingestion**, **canonical storage**, and **reference resolution** correct so planners never see format-specific snowflakes. Agents editing `internal/templates`, template-related CLI in `internal/app`, or `templates` SQLite schema should follow this.

## 2. When to use this skill

- Adding or changing decoders (YAML/JSON/TOML/HCL), normalization, validation, export.
- Changing `template import|validate|list|show|export` or resolution for `open`/`show`/`export` template refs.
- Touching `templates` table migrations / `StoredTemplate` / `logical_id`.

## 3. Core concepts

- **Template IR** (`internal/templates` — `IR`, `WindowIR`, `PaneIR`): single normalized model (identity, label, tags, `target_kinds`, variables, windows/panes, tool/command, split, cwd, env, focus, metadata).
- **Ingest formats:** files decode → IR via per-format decoders; **not** parallel execution models.
- **Normalization** (`NormalizeIR`, `ValidateTemplateIR`): canonical `target_kinds`, sorted/deduped tags/kinds, split aliases → `right`/`bottom`, etc.
- **Canonical persistence:** SQLite `templates.canonical_json` (stable wire JSON with sorted map keys as `k`/`v` arrays) + **fingerprint** `hash` (unique); **`logical_id`** column (migration v4) mirrors IR `id` for queries — **metadata only**, not a second execution substrate.
- **Resolution precedence** (template-only string; **workspace id** is handled first in `workspaces.Service.OpenByName`):  
  **1)** `templates.id` (row UUID) → **2)** unique **`logical_id`** among imports → **3)** bundle `workspaces.yaml` template id.  
  Multiple rows same `logical_id` → **`AmbiguousLogicalIDError`** (lists row ids); no silent pick.
- **One IR, one planner, one path:** `workspaces.BuildPlanFromIR` consumes IR only; bundle templates enter via `FromWorkspaceTemplate`.

## 4. What exists today

- **Package:** `internal/templates/` — `ir.go`, `normalize.go`, `validate.go`, `canonical.go`, `hash.go`, `ingest.go`, `decode.go`, decoders, `resolution.go`, `export_format.go` (YAML/TOML export from IR), `importexport.go`, tests including `resolution_test.go`.
- **State:** `internal/state/templates.go` — `UpsertImportedTemplate`, `ListTemplates`, `ListTemplatesByLogicalID`, `GetTemplate`.
- **CLI:** `internal/app/template_cmd.go` + `cmd/blackframe/main.go` branches.
- **Export:** `json` (canonical), `yaml`, `toml` from **normalized IR** — not original file replay.

## 5. Rules / invariants

- **No format-specific execution** in planners or tmux layer — only IR.
- **Do not** store “the truth” in multiple competing shapes (canonical JSON is primary; `logical_id` is index).
- **Do not** add a template scripting DSL or arbitrary code execution in templates.
- **Ambiguity surfaced**, not hidden (duplicate logical ids → error with candidates).
- **HCL export** not implemented; do not claim it without code.

## 6. Common pitfalls

- Bypassing `ResolveTemplateIR` / `ResolveTemplateReference` and calling `GetTemplate` only by UUID when the product should accept logical ids.
- Exporting or documenting “perfect round-trip to original HCL/YAML syntax” — export is **normalized**.
- Adding workspace resolution into template package — workspace tier stays in `internal/workspaces`.

## 7. Safe extension points

- New **ingest format:** new decoder file + `DecodeFile` switch + tests + example under `configs/examples/template-ingest/` if useful.
- **Export:** additional serialization from IR only, clearly documented as normalized.
- **Resolution:** tighten errors or add optional flags only with README + tests (avoid magic defaults).

## 8. Validation / test expectations

- `go test ./internal/templates/...` — precedence, ambiguity, YAML fingerprint round-trip, import upsert.
- After migration changes: `internal/state` tests for schema version / columns.

## 9. Related files and packages

| What | Where |
|------|--------|
| IR + decoders + resolution | `internal/templates/*.go` |
| SQLite `templates` | `internal/state/db.go` (migrations), `internal/state/templates.go` |
| Bundle → IR | `internal/templates/convert.go`, `pkg/models` workspace templates |
| Planning consumer | `internal/workspaces/plan.go` (`BuildPlanFromIR`) |
| Human precedence table | `README.md` (Template section) |

**Prerequisite:** [../blackframe-bootstrap/SKILL.md](../blackframe-bootstrap/SKILL.md). For open/resume side effects: [../blackframe-workspaces/SKILL.md](../blackframe-workspaces/SKILL.md).
