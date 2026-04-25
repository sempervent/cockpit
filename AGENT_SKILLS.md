# Agent Skills

This repository has focused skill documents for coding agents. Read `AGENTS.md` and `SPEC.md` first when the task is broad, then use the smallest skill set that matches the files you will touch.

## Routing

- `skills/blackframe-bootstrap/SKILL.md`: start here for repo architecture, local bootstrap, current CLI/TUI surface, and package boundaries.
- `skills/blackframe-templates/SKILL.md`: use for `internal/templates`, template import/export/validation, canonical JSON, logical ids, and template CLI behavior.
- `skills/blackframe-workspaces/SKILL.md`: use for `internal/workspaces`, workspace state, target resolution, planning, open/reopen/resume, and execution flows.
- `skills/blackframe-inspect-repair/SKILL.md`: use for `internal/inspect`, `internal/health`, doctor/inspect/repair CLI, consistency classes, and safe repair behavior.
- `skills/blackframe-ui/SKILL.md`: use for `internal/ui` and TUI-facing `internal/app.TUIService` wiring.

## Common Reading Orders

- Template import/export: bootstrap + templates.
- Open/resume execution: bootstrap + workspaces.
- Doctor, inspect, or repair: bootstrap + inspect-repair.
- Bubble Tea cockpit work: bootstrap + ui.
- TUI action that opens workspaces/templates: bootstrap + ui + workspaces.
- TUI display of inspection data: bootstrap + ui + inspect-repair.

Do not read every skill by default. Keep context focused and follow the package boundary owned by the skill you selected.

