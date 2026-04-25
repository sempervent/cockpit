# SPEC.md
# Project Spec: Terminal-Native Homelab Cockpit
## Working title: `blackframe` (placeholder)
## 1. Summary
This project is a **tmux-backed Go TUI homelab cockpit** that orchestrates other terminal tools, persistent sessions, and operator workflows from a single terminal-native control plane.
It is **not**:
- a replacement for tmux
- a replacement for k9s
- a web dashboard
- a terminal emulator
- a generic launcher with no memory or context
It **is**:
- a **workspace orchestrator** for homelab and infrastructure operations
- a **terminal-native control plane for humans**
- a **stateful shell around interactive tools**
- a **persistent session broker** that runs well inside tmux
- a **workflow-aware operator cockpit**
The core idea is to make homelab operations feel like entering a ship’s bridge rather than rummaging through shell history and half-dead tabs like a raccoon in a radio shack dumpster.
---
## 2. Goals
### Primary goals
1. Provide a single Go TUI entry point for common homelab workflows.
2. Orchestrate full-screen terminal tools like `k9s`, `lazydocker`, `btop`, `nvim`, `ssh`, `journalctl`, `codex`, `cursor-cli`, `openclaw`, etc.
3. Persist sessions and layouts via **tmux**, not bespoke in-process terminal emulation.
4. Run cleanly **inside an existing tmux session**.
5. Avoid collisions with `Ctrl-a` prefix workflows.
6. Provide fast movement between contexts:
   - clusters
   - hosts
   - services
   - logs
   - coding sessions
   - diagnostics
   - runbooks
7. Encode operator intent, not just commands:
   - “open cluster triage workspace”
   - “attach to pi-k3s-0”
   - “tail gateway logs”
   - “resume ai-node coding session”
   - “open infra debugging layout”
### Secondary goals
1. Strong configuration model.
2. Keyboard-first UX.
3. Project/workspace awareness.
4. Recoverability after disconnects or host restarts.
5. Good default ergonomics for homelab use without becoming enterprise sludge.
---
## 3. Non-goals
1. Do **not** implement a terminal emulator from scratch.
2. Do **not** embed arbitrary TUIs in custom widgets unless absolutely necessary.
3. Do **not** replace tmux pane management internals.
4. Do **not** build a browser UI in phase 1.
5. Do **not** attempt to be a full observability platform.
6. Do **not** depend on Kubernetes specifically; k8s should be one adapter among many.
7. Do **not** become a YAML labyrinth before the core session model works.
---
## 4. Product concept
The application is an **outer TUI shell** that controls **inner terminal sessions** hosted by tmux.
### Mental model
- The user launches the cockpit.
- The cockpit shows known workspaces, hosts, services, tools, recent sessions, and commands.
- Selecting an item does one of:
  - switch to an existing tmux window/pane/session
  - create a new tmux workspace from a template
  - open a tool bound to a context
  - run an action and stream status
- The TUI acts as a **control surface**, not a replacement terminal.
### Examples of workflows
#### Example: Kubernetes triage
A command palette entry like:
`cluster:prod triage`
Creates or resumes a tmux layout containing:
- `k9s`
- `kubectl logs -f` pane
- `stern` or `journalctl`
- a shell with the right kube context
- a notes pane or `nvim` scratch buffer
#### Example: Host debugging
A command like:
`host:gateway debug`
Creates or resumes:
- SSH shell into `gateway`
- `btop`
- logs pane
- service status pane
- notes pane
- optional docs/runbook view
#### Example: AI node coding session
A command like:
`project:onnx-grafana code`
Creates or resumes:
- repo shell
- `nvim`
- `git status` shell
- `codex` pane
- logs/test pane
- docs pane
---
## 5. User personas
### Primary persona
A homelab operator/devops generalist who:
- lives in terminal tools
- already uses tmux
- prefers keyboard-driven workflows
- switches between infra, code, logs, and notes constantly
- wants persistence and repeatability
- does not want a browser for everything
### Secondary persona
A developer/operator managing:
- Raspberry Pis
- Kubernetes clusters
- Docker hosts
- NAS devices
- network gear
- AI boxes
- runbooks and repo workflows
---
## 6. Operating assumptions
1. User is comfortable with tmux.
2. User may already be **inside tmux** when launching the app.
3. `Ctrl-a` is **off limits** as an application prefix.
4. The system must function well over SSH.
5. Terminal applications launched by the cockpit must remain usable independently if needed.
6. Recovery and resumability matter more than fancy rendering tricks.
---
## 7. Core architectural decision
## Use tmux as the execution and persistence substrate.
This is the central decision.
The app should control tmux via:
- shelling out to `tmux`
- parsing machine-readable output
- optionally using tmux control mode later if needed
### Why tmux
- mature terminal multiplexing
- session persistence
- pane/window/layout model already solved
- robust over SSH
- natural habitat for running other TUIs
- supports detached/background execution
- does not force this app to become a terminal emulator
### Anti-decision
Do **not** attempt phase 1 with embedded PTY rendering for arbitrary full-screen tools. That road is a velvet-lined trapdoor into emulator hell.
---
## 8. High-level system architecture
```text
+------------------------------------------------------+
|                 Go TUI (Bubble Tea)                  |
|------------------------------------------------------|
| Navigation | Palette | State | Context | Keymaps     |
+--------------------------+---------------------------+
                           |
                           v
+------------------------------------------------------+
|               Application Service Layer              |
|------------------------------------------------------|
| Workspace Manager | Tool Registry | Host Registry    |
| Session Resolver  | Layout Engine  | Action Runner   |
+--------------------------+---------------------------+
                           |
                           v
+------------------------------------------------------+
|                    tmux Adapter                      |
|------------------------------------------------------|
| create session | split panes | send keys | capture   |
| list sessions  | switch client| kill pane | metadata |
+--------------------------+---------------------------+
                           |
                           v
+------------------------------------------------------+
|                 External Tools / CLIs                |
|------------------------------------------------------|
| k9s | lazydocker | btop | ssh | nvim | codex | etc   |
+------------------------------------------------------+
                           |
                           v
+------------------------------------------------------+
|                  Config + Local State                |
|------------------------------------------------------|
| YAML/TOML config | sqlite/json cache | logs | hooks  |
+------------------------------------------------------+

⸻

9. Key product abstractions

9.1 Workspace

A named, persistent operational context.

Examples:

* cluster-prod-triage
* gateway-debug
* ai-node-dev
* pi-k3s-0-maintenance
* storage-health

A workspace contains:

* identity
* tags
* associated hosts/services/projects
* layout template
* tool set
* launch policy
* last-used metadata
* tmux linkage

9.2 Layout

A declarative arrangement of panes/windows/tools.

Examples:

* two-pane shell + logs
* four-pane infra triage
* coding layout
* monitoring layout
* kubernetes incident layout

A layout specifies:

* windows
* panes
* commands
* focus target
* whether panes are ephemeral or persistent

9.3 Tool adapter

A registered way to launch and identify an external tool.

Examples:

* k9s
* ssh
* shell
* btop
* journalctl
* nvim
* lazydocker
* codex
* cursor-cli
* openclaw

A tool adapter defines:

* binary/command
* args template
* context inputs
* environment vars
* startup behavior
* detection rules
* health checks
* optional icon/label
* whether it is fullscreen or passive

9.4 Context target

A typed subject against which tools operate.

Examples:

* host
* cluster
* service
* repo/project
* container
* note/runbook
* log source

9.5 Action

A command the user invokes from UI or palette.

Examples:

* OpenWorkspace
* ResumeLast
* AttachHost
* TailLogs
* OpenK9s
* OpenShell
* RestartService
* CopySSHCommand
* RevealTmuxWindow

9.6 Session binding

Mapping between logical workspace state and physical tmux state.

This tracks:

* tmux session name
* window id
* pane ids
* active command/tool in each pane
* last attach time
* dirty/recoverable state

⸻

10. Functional requirements

10.1 Navigation and UI

The app must provide:

1. A home screen showing:
    * recent workspaces
    * favorite workspaces
    * hosts
    * tools
    * projects
    * alerts/tasks (optional later)
2. A searchable command palette.
3. Fast filters by:
    * host
    * tag
    * project
    * tool
    * environment
4. Keyboard-first interaction.
5. A context inspector panel showing the selected workspace/tool details.
6. A status bar with current scope and hints.
7. A way to jump to live tmux targets immediately.

10.2 Workspace lifecycle

The app must support:

1. Create workspace from template.
2. Resume existing workspace.
3. Rename workspace.
4. Favorite/pin workspace.
5. Archive stale workspace metadata.
6. Rebuild a workspace layout if panes are missing.
7. Open a workspace in the current tmux session or a detached session.
8. Attach directly to the underlying tmux session.

10.3 Tool orchestration

The app must support:

1. Registering tools with templates.
2. Launching tools against a context.
3. Detecting if a tool is already running inside a workspace.
4. Switching focus to the pane/window running a tool.
5. Starting additional panes on demand.
6. Running non-interactive commands and capturing output.
7. Sending keys or commands to panes where appropriate.

10.4 Host and cluster awareness

The app must support:

1. Host registry entries with:
    * hostname
    * ssh target
    * tags
    * environment
    * notes
2. Cluster entries with:
    * kubeconfig context
    * namespace defaults
    * tags
3. Project entries with:
    * repo path
    * tags
    * commands
4. Service entries with:
    * log commands
    * health commands
    * associated hosts/projects

10.5 tmux integration

The app must support:

1. Enumerating sessions/windows/panes.
2. Creating sessions if absent.
3. Creating windows and panes from templates.
4. Switching client focus.
5. Sending commands into panes.
6. Capturing pane output for lightweight previews.
7. Marking ownership/metadata of panes and windows.
8. Running safely both inside and outside tmux.

10.6 Persistence

The app must persist:

1. workspace metadata
2. recent items
3. favorites
4. last-used timestamps
5. template definitions
6. host/project/cluster/service registry
7. pane-to-tool bindings
8. optional command history

Initial implementation can use:

* JSON/TOML/YAML config for declared inventory
* SQLite or BoltDB/Badger or JSON for runtime state

Preferred phase 1: config files + sqlite

⸻

11. Non-functional requirements

1. Must be responsive over SSH.
2. Must start fast.
3. Must fail gracefully when tmux is unavailable.
4. Must degrade gracefully when optional tools are absent.
5. Must not corrupt user tmux sessions.
6. Must avoid brittle screen scraping as primary control.
7. Must work on Linux and macOS.
8. Must be easy to build as a static-ish Go binary.
9. Must be understandable and hackable by one operator.

⸻

12. Interaction model

12.1 Main screens

Initial screens:

1. Home
2. Workspaces
3. Hosts
4. Projects
5. Tools
6. Command palette
7. Session inspector
8. Config/health screen

12.2 Keyboard model

Because the app runs inside tmux, keybinding design must avoid prefix warfare.

Principles

1. No Ctrl-a prefix.
2. Avoid conflicting with common tmux defaults where practical.
3. Prefer:
    * / search
    * : command palette
    * Tab cycle focus
    * Enter open
    * Esc back/close
    * j/k navigation
    * g jump/group
    * [ and ] previous/next panel or item
    * ? help
4. Allow all keybindings to be remapped in config.

Proposed default bindings

* : open command palette
* / search/filter
* j / k move list cursor
* h / l move pane focus in app UI
* Enter open or attach
* o open workspace
* a attach to tmux target
* n create new workspace from template
* r resume last workspace
* p pin/favorite
* d detach/reveal underlying tmux session
* s show session details
* t tool picker
* w workspace picker
* H host picker
* P project picker
* ? help overlay
* q quit app UI
* Ctrl-r refresh state
* Ctrl-f fuzzy find globally

Reserved:

* do not use Ctrl-a
* minimize use of raw control sequences commonly intercepted by terminals/tmux

⸻

13. Data model

13.1 Configuration files

config.yaml

Global settings:

app:
  default_shell: /bin/bash
  state_db: ~/.local/share/blackframe/state.db
  log_file: ~/.local/state/blackframe/app.log
  prefer_tmux_control_mode: false
ui:
  theme: auto
  show_icons: true
  confirm_destructive_actions: true
tmux:
  session_prefix: blackframe
  socket_name: ""
  prefer_current_client: true
  create_detached_by_default: false
keys:
  palette: ":"
  search: "/"
  help: "?"

hosts.yaml

hosts:
  - id: gateway
    label: gateway
    ssh: root@gateway
    tags: [network, opnsense, critical]
    notes: OPNsense segmented lab gateway
  - id: pi-k3s-0
    label: pi-k3s-0
    ssh: sempervent@pi-k3s-0
    tags: [k3s, arm64, cluster]

clusters.yaml

clusters:
  - id: homelab
    label: homelab
    kube_context: homelab
    default_namespace: default
    tags: [kubernetes, k3s]

projects.yaml

projects:
  - id: onnx-grafana
    label: ONNX Grafana Plugin
    path: /apps/onnx-grafana
    tags: [go, typescript, grafana, ai]

tools.yaml

tools:
  - id: shell
    command: "{{ .Shell }}"
    interactive: true
    kind: shell
  - id: ssh
    command: "ssh {{ .Target.SSH }}"
    interactive: true
    kind: remote-shell
  - id: k9s
    command: "k9s --context {{ .Target.KubeContext }}"
    interactive: true
    kind: cluster-ui
  - id: btop
    command: "btop"
    interactive: true
    kind: monitor
  - id: codex
    command: "codex"
    interactive: true
    kind: agent-cli

workspaces.yaml

templates:
  - id: cluster-triage
    label: Cluster Triage
    tags: [kubernetes, triage]
    targets: [cluster]
    windows:
      - name: main
        panes:
          - tool: k9s
            target: "{{ .Cluster }}"
          - tool: shell
            command: "kubectl config use-context {{ .Cluster.KubeContext }} && exec $SHELL"
          - tool: shell
            command: "kubectl get pods -A -w"
          - tool: shell
            command: "stern ."

13.2 Runtime database tables

Suggested SQLite tables:

* workspaces
* workspace_bindings
* workspace_events
* favorites
* recent_items
* tool_runs
* pane_bindings
* app_state

Example: workspaces

* id
* name
* template_id
* target_type
* target_id
* tmux_session
* status
* created_at
* updated_at
* last_attached_at

Example: pane_bindings

* id
* workspace_id
* tmux_window_id
* tmux_pane_id
* tool_id
* target_type
* target_id
* command
* status

⸻

14. tmux integration spec

14.1 tmux naming strategy

All app-managed sessions should use a prefix:
blackframe:<workspace-id>

Examples:

* blackframe:gateway-debug
* blackframe:cluster-homelab-triage

App-managed windows may use labels like:

* main
* logs
* code
* notes
* monitor

Rationale

Avoid collisions with arbitrary user tmux sessions.

14.2 Pane ownership

Each app-created pane should have metadata stored externally in SQLite.
Do not rely solely on pane titles.

Potential optional metadata channels:

* pane title
* environment variable markers
* startup command wrapper
* external registry only

Preferred phase 1:

* external registry
* optional pane title tagging for debugging

14.3 Current-client behavior

When launched inside tmux:

* prefer to create or switch within the current tmux server/client
* optionally open workspaces in detached mode

When launched outside tmux:

* may create a detached session and attach
* or may open a plain TUI mode with reduced functionality and prompt user

14.4 Supported tmux operations

Wrapper functions:

* HasSession(name)
* NewSession(name, detached bool)
* ListSessions()
* ListWindows(session)
* ListPanes(session/window)
* SplitPane(target, direction, size)
* NewWindow(session, name)
* SendKeys(pane, command)
* CapturePane(pane, lines)
* SelectPane(pane)
* SelectWindow(window)
* AttachSession(name)
* SwitchClient(target)
* KillPane(pane)
* KillWindow(window)
* KillSession(name)

⸻

15. Application modules / Go package layout

cmd/blackframe/
  main.go
internal/app/
  app.go
  bootstrap.go
internal/ui/
  model.go
  update.go
  view.go
  theme.go
  keymap.go
  components/
internal/palette/
  palette.go
  commands.go
internal/config/
  loader.go
  schema.go
  types.go
internal/state/
  db.go
  migrations.go
  repositories/
internal/workspaces/
  service.go
  templates.go
  bindings.go
  resolver.go
internal/tools/
  registry.go
  launcher.go
  adapters.go
  templates.go
internal/targets/
  hosts.go
  clusters.go
  projects.go
  services.go
internal/tmux/
  client.go
  commands.go
  parser.go
  layout.go
internal/actions/
  actions.go
  runner.go
internal/logging/
  log.go
internal/health/
  checks.go
pkg/models/
  workspace.go
  tool.go
  target.go

⸻

16. UI component spec

16.1 Home screen

Shows:

* recent workspaces
* pinned workspaces
* quick actions
* health warnings
* available environments
* current tmux server status

16.2 Workspace list

Columns:

* name
* target
* status
* last used
* tags
* tmux session present?
* favorite?

16.3 Context detail panel

Shows:

* description
* underlying command(s)
* target metadata
* last execution
* current tmux bindings
* quick actions

16.4 Command palette

Fuzzy-searchable commands:

* open workspace
* create from template
* resume last
* open host shell
* open k9s
* reveal pane
* run health checks
* reload config
* inspect tmux state

16.5 Session inspector

Shows:

* tmux sessions
* windows
* panes
* pane commands
* ownership status
* orphaned sessions/panes

This screen is critical. Without it, ghosts accumulate in the machine.

⸻

17. Tool adapter spec

A tool adapter is a declarative or code-backed way of launching tools.

Adapter fields

* id
* label
* kind
* command_template
* interactive
* requires_target_type
* env
* cwd_strategy
* detect_command
* tags

Examples

Shell adapter

- id: shell
  label: Shell
  kind: shell
  command: "exec ${SHELL:-/bin/bash}"
  interactive: true

SSH adapter

- id: ssh
  label: SSH
  kind: remote-shell
  command: "ssh {{ .Target.SSH }}"
  interactive: true
  requires_target_type: host

k9s adapter

- id: k9s
  label: K9s
  kind: cluster-ui
  command: "k9s --context {{ .Target.KubeContext }}"
  interactive: true
  requires_target_type: cluster

Codex adapter

- id: codex
  label: Codex CLI
  kind: agent-cli
  command: "codex"
  interactive: true
  requires_target_type: project

⸻

18. Workspace template spec

Templates are the project’s force multiplier. They turn repeated rituals into one movement.

Template fields

* id
* label
* description
* tags
* target_types
* variables
* windows
* hooks

Window fields

* name
* focus
* panes

Pane fields

* tool
* command (optional override)
* target_ref
* split
* size
* cwd
* env (string map; values support the same `text/template` + `targets.Data` expansion as `command`; entries that render empty are omitted so preset environment variables are not clobbered)
* restart_policy

Example template

Standalone ingest fixtures (validate/import without editing `workspaces.yaml`) and a per-file catalog live under `configs/examples/template-ingest/`; see `configs/examples/template-ingest/README.md`.

templates:
  - id: host-debug
    label: Host Debug
    description: Standard host debugging workspace
    target_types: [host]
    windows:
      - name: main
        panes:
          - tool: ssh
            target_ref: primary
          - tool: shell
            command: "btop"
            split: right
          - tool: shell
            command: "journalctl -f"
            split: bottom
          - tool: shell
            command: "exec ${SHELL:-/bin/bash}"
            split: bottom

⸻

19. Health and diagnostics

The app should expose a diagnostics screen with checks for:

* tmux binary available
* tmux server reachable
* config files valid
* sqlite writable
* required tools present in PATH
* duplicate workspace ids
* invalid target references
* stale/orphaned pane bindings

This matters because these systems decay in the dark like teeth in a mining town.

⸻

20. Logging and observability

Logs

Write structured logs to:

* stderr in debug mode
* rotating file in normal mode

Event types

* app_started
* config_loaded
* workspace_created
* workspace_resumed
* pane_created
* tool_launched
* tmux_command_failed
* orphan_detected
* config_reload

Optional later metrics

* workspace launches
* session resume frequency
* tool usage counts
* startup latency

⸻

21. Error handling requirements

The app must:

1. Report missing tools clearly.
2. Distinguish between:
    * config error
    * tmux error
    * launch error
    * missing target
    * pane binding mismatch
3. Offer remediation suggestions where possible.
4. Avoid hard crash for non-fatal issues.
5. Allow user to inspect raw error output.

⸻

22. Security considerations

1. Do not store secrets in workspace metadata if avoidable.
2. Respect user SSH config rather than duplicating auth logic.
3. Avoid shell interpolation vulnerabilities in template expansion.
4. Prefer structured variable expansion and safe escaping.
5. Be careful with send-keys; never blindly interpolate untrusted strings.
6. Avoid accidentally capturing sensitive pane content into logs.

⸻

23. MVP scope

Phase 1 MVP

The MVP should support:

Required

1. Home screen
2. Command palette
3. Host/project/cluster registry
4. Tool registry
5. Workspace templates
6. Create/resume workspace
7. tmux-backed layouts
8. Attach/reveal session
9. Session inspector
10. Persistent recent/favorites state

Supported tools in MVP

* shell
* ssh
* k9s
* btop
* lazydocker
* nvim
* codex (generic CLI adapter)
* arbitrary command adapter

Must-have workflows

* open host debug workspace
* open cluster triage workspace
* open project coding workspace
* resume last workspace
* switch to running tool pane

Explicitly deferred

* embedded terminal rendering
* alerts feed
* plugin marketplace
* distributed multi-user mode
* web UI
* in-app markdown rendering sophistication
* full RBAC

⸻

24. Post-MVP roadmap

Phase 2

1. Better previews from pane capture
2. Hooks and automation
3. Runbook integration
4. Notes/scratchpad integration
5. Richer target relationships
6. Better import/export

Phase 3

1. Plugin interface
2. tmux control mode support
3. Remote state sync
4. lightweight event bus
5. generated workflows from templates and history

Phase 4

1. optional agentic orchestration layer
2. “open diagnostic bundle” meta-actions
3. suggested workspaces based on current incidents or recent activity
4. workflow macros

⸻

25. Proposed CLI interface

The TUI is primary, but a CLI wrapper should exist.

Commands

blackframe
blackframe open workspace gateway-debug
blackframe open host gateway
blackframe open cluster homelab --template cluster-triage
blackframe resume last
blackframe tmux inspect
blackframe config validate
blackframe doctor

Rationale

A CLI surface makes the project scriptable and testable.

⸻

26. Testing strategy

Unit tests

* config parsing
* template resolution
* command rendering
* state transitions
* keymap loading
* tmux output parsing

Integration tests

* create session
* create layout
* bind panes
* resume workspace
* inspect orphaned panes

Manual smoke tests

* launched inside tmux
* launched outside tmux
* SSH session over slow link
* missing binary behavior
* recover from killed pane/window/session

Use real tmux in integration tests where possible.

⸻

27. Build and packaging

Language/runtime

* Go stable release
* Bubble Tea / Lip Gloss / Bubbles for UI
* SQLite driver for runtime state

Deliverables

* single binary
* sample config set
* man page or CLI docs
* example workspace templates

Platforms

* Linux amd64
* Linux arm64
* macOS arm64
* macOS amd64

⸻

28. Open questions

1. Use SQLite or plain JSON for runtime state?
    * recommendation: SQLite
2. Use YAML or TOML for config?
    * recommendation: YAML for templates/inventory
3. How much pane output preview is worth building?
    * phase 1: minimal recent-line capture only
4. Should the app manipulate the current tmux client directly or create dedicated sessions only?
    * recommendation: dedicated prefixed sessions by default
5. How much should workspace templates know about environment-specific variables?
    * enough for utility, not enough to become an Ansible knockoff in a leather jacket

⸻

29. Recommended technology choices

Core

* Go
* Bubble Tea
* Lip Gloss
* SQLite
* tmux command wrapper

Optional

* Cobra for CLI wrapper
* Viper only if config complexity grows, otherwise avoid unnecessary magic
* fuzzing for command/template rendering later

Recommendation

Keep dependencies lean. This is a cockpit, not a Christmas tree.

⸻

30. Naming ideas

Possible project names:

* blackframe
* grimdock
* deckwatch
* voidbridge
* rackshade
* opshroud
* ironhush
* bridgeburn
* coldpane
* stackwake

More neutral names:

* helmshell
* rackpilot
* opdeck
* homedeck
* muxboard

⸻

31. Definition of done for MVP

The MVP is done when a user can:

1. launch the app inside tmux
2. see configured hosts/projects/clusters
3. open a predefined workspace template
4. have the app create a tmux session with multiple panes/windows
5. run external tools in those panes
6. leave and later resume that workspace
7. inspect session state from inside the app
8. avoid any dependency on Ctrl-a
9. recover from common breakage without editing internals
10. feel that they now have a coherent operational cockpit rather than a nest of detached terminal larvae

⸻

32. Initial implementation order

1. config loader
2. tmux wrapper
3. runtime state store
4. workspace service
5. minimal Bubble Tea home view
6. command palette
7. workspace open/resume flow
8. session inspector
9. host/project/cluster targeting
10. polish and docs

⸻

33. First repository skeleton

blackframe/
  cmd/blackframe/main.go
  internal/
  configs/examples/
    config.yaml
    hosts.yaml
    clusters.yaml
    projects.yaml
    tools.yaml
    workspaces.yaml
  testdata/
  Makefile
  README.md
  SPEC.md

⸻

34. Final statement

This project is best understood as a tmux-backed, Go-built, terminal-native homelab cockpit: a persistent operator workspace orchestrator that composes existing tools into a coherent control plane for human action.

The wrong version of this project tries to render every terminal app itself and dies screaming in edge cases.

The right version stands on tmux, speaks in workspaces, remembers context, and lets the operator move through the homelab like they finally own the map.
