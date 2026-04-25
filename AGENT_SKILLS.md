# Agent skills (blackframe)

Short router for **coding agents**. Full product rules: [`AGENTS.md`](AGENTS.md), [`SPEC.md`](SPEC.md). **Design law:** tmux is the execution substrate; tmux only in [`internal/tmux`](internal/tmux).

## Skills

| Skill | Path | Use when |
|--------|------|----------|
| **Bootstrap** | [skills/blackframe-bootstrap/SKILL.md](skills/blackframe-bootstrap/SKILL.md) | First read, package map, CLI overview, what not to do |
| **Templates** | [skills/blackframe-templates/SKILL.md](skills/blackframe-templates/SKILL.md) | `internal/templates`, template IR, import/export, `template` CLI, resolution precedence |
| **Workspaces** | [skills/blackframe-workspaces/SKILL.md](skills/blackframe-workspaces/SKILL.md) | `internal/workspaces`, `open`/`resume`, planning, tmux apply, targets, relevant `internal/state` |
| **Inspect / repair** | [skills/blackframe-inspect-repair/SKILL.md](skills/blackframe-inspect-repair/SKILL.md) | `internal/inspect`, `internal/health`, doctor, stale/drift/orphan, repair CLI |
| **UI** | [skills/blackframe-ui/SKILL.md](skills/blackframe-ui/SKILL.md) | `internal/ui`, Bubble Tea, thin shell over services |

## Reading order (examples)

- **Template import/export, logical id, canonical JSON** → bootstrap → **templates**
- **Open workspace, resume, layout, tmux session naming** → bootstrap → **workspaces**
- **Doctor, inspect workspace/sessions, repair, consistency** → bootstrap → **inspect-repair**
- **TUI / cockpit / keymaps / snapshots** → bootstrap → **ui** (and **workspaces** if you touch open/plan)

## Note

There is **no** separate `blackframe-tmux` skill yet: adapter surface lives under **workspaces** + constraints in **ui**. Split it out only if `internal/tmux` grows large standalone workflows.
