# blackframe

Blackframe is a tmux-backed Go TUI homelab cockpit. It keeps terminal tools in tmux, models operator work as persistent workspaces, and uses the TUI as a thin control surface over config, state, tmux inspection, and workspace actions.

```mermaid
flowchart LR
    ui[Bubble Tea TUI] --> actions[Actions]
    actions --> workspaces[Workspace Service]
    workspaces --> state[(SQLite State)]
    workspaces --> tmux[tmux Adapter]
    workspaces --> config[Declarative Config]
    tmux --> sessions[tmux Sessions]
    sessions --> tools[Terminal Tools]
```

Start with [Getting Started](getting-started.md).
