# AGENTS.md
# Agent instructions for `blackframe`
## Project: tmux-backed Go TUI homelab cockpit
This file tells coding agents how to work in this repository. It defines architecture intent, boundaries, coding standards, and the order of operations for changes. Follow it tightly. The whole point is to prevent cleverness from mutating into terminal-haunting sludge.
---
## 1. Mission
`blackframe` is a **tmux-backed Go TUI** that acts as a **terminal-native homelab cockpit**.
It orchestrates:
- persistent workspaces
- tmux sessions/windows/panes
- terminal tools like `k9s`, `ssh`, `btop`, `lazydocker`, `nvim`, `codex`, `cursor-cli`, `openclaw`, and arbitrary CLIs
- operator workflows across hosts, clusters, projects, and services
The app is:
- a **workspace orchestrator**
- a **human control plane**
- a **shell around other interactive tools**
- a **session broker backed by tmux**
The app is not:
- a terminal emulator
- a replacement for tmux
- a web dashboard
- a generic launcher with no memory
- a one-off TUI with no persistence model
---
## 2. Primary design law
### tmux is the execution substrate.
Every agent must preserve this decision.
That means:
- run tools in tmux panes/windows/sessions
- persist workspaces via tmux + local state
- use a Go TUI as the outer control surface
- do **not** build arbitrary terminal rendering for full-screen tools in-process unless specifically directed in a future phase
If a proposed implementation smells like “we can just embed the subprocess in a widget,” stop. That road leads to terminal emulator complexity, and terminal emulator complexity is where otherwise good projects go to be flayed alive by edge cases.
---
## 3. Project goals
Agents must optimize for these goals:
1. A single terminal-native entry point for homelab workflows.
2. Strong tmux integration and persistent sessions.
3. Keyboard-first ergonomics.
4. Smooth operation inside tmux.
5. No dependence on `Ctrl-a` as a prefix.
6. Fast switching between hosts, clusters, services, projects, logs, and code workflows.
7. Strong workspace abstraction.
8. Clear separation between config, runtime state, orchestration logic, and UI.
9. Easy maintenance by one operator.
10. Linux and macOS support.
---
## 4. Non-goals
Agents must avoid drifting into these:
1. Building a terminal emulator.
2. Replacing tmux internals.
3. Making Kubernetes the whole product.
4. Shipping a browser UI in early phases.
5. Building a giant plugin ecosystem before the core works.
6. Turning config into a sprawling unbounded DSL.
7. Hiding operational behavior behind “magic” abstractions that obscure tmux reality.
---
## 5. Working principles
### 5.1 Prefer directness over cleverness
Use plain Go, explicit types, and clear control flow.
### 5.2 Keep the UI thin
Business logic belongs in services and adapters, not Bubble Tea update functions.
### 5.3 Keep tmux interactions isolated
All tmux command construction/parsing belongs in a dedicated package.
### 5.4 Runtime state is real
Workspace bindings, recent items, favorites, and pane ownership belong in persistent runtime state.
### 5.5 Config is declarative
Hosts, clusters, tools, and workspace templates are configuration, not hardcoded tables.
### 5.6 Recoverability matters
The app should survive:
- missing binaries
- stale tmux panes
- renamed or killed sessions
- invalid config
- partial runtime state corruption where possible
### 5.7 The repo must remain boring to navigate
Agents should not create deep, ornamental directory structures just because they can.
---
## 6. Required architecture
Agents must preserve the following high-level structure:
```text id="hoat6m"
Go TUI (Bubble Tea)
  -> app services
    -> workspace orchestration
    -> tool registry / launcher
    -> target registries
    -> runtime state
    -> tmux adapter
      -> tmux server/client
        -> external terminal tools

Required separation

* internal/ui: presentation and interaction only
* internal/workspaces: workspace lifecycle and binding logic
* internal/tools: tool registry and launch behavior
* internal/targets: hosts/clusters/projects/services inventory handling
* internal/tmux: all tmux command execution/parsing/layout application
* internal/state: runtime persistence
* internal/config: static/declarative config loading and validation
* internal/actions: app-level actions invoked from palette/UI

Do not blur these layers casually.

⸻

7. Expected repository layout

Agents should target this layout unless explicitly asked to change it:

cmd/blackframe/
  main.go
internal/app/
internal/ui/
internal/palette/
internal/config/
internal/state/
internal/workspaces/
internal/tools/
internal/targets/
internal/tmux/
internal/actions/
internal/logging/
internal/health/
pkg/models/
configs/examples/
testdata/

Add files only where they strengthen this shape.

⸻

8. Technology expectations

Language

* Go

UI

* Bubble Tea
* Lip Gloss
* Bubbles as needed

State

* SQLite preferred for runtime state
* YAML preferred for declarative config

tmux integration

* shell out to tmux commands first
* parse structured output carefully
* consider tmux control mode only in a later phase when justified

CLI

* keep a direct CLI entry point
* a small CLI surface is good
* avoid making CLI framework complexity dominate the repo

⸻

9. Keyboard and interaction rules

This app must work well inside tmux, including environments where the user uses Ctrl-a as prefix.

Therefore:

* Ctrl-a is off limits
* avoid hard dependency on other prefix combinations likely to collide with tmux
* prefer:
    * :
    * /
    * j k h l
    * Tab
    * Enter
    * Esc
    * ?
* all keybindings should be remappable eventually

Agents must not introduce keybinding assumptions that require a dedicated prefix system unless explicitly designed and documented.

⸻

10. tmux rules

10.1 All tmux work goes through the adapter

Do not scatter exec.Command("tmux", ...) throughout the codebase.

10.2 Use app-managed naming

Use deterministic names for app-managed sessions, e.g.:

* blackframe:<workspace-id>

10.3 Track pane ownership in runtime state

Do not rely only on pane titles or scraping visible content.

10.4 Be conservative

Never assume tmux state is exactly what the app last wrote.

10.5 Do not mutate unrelated user sessions recklessly

App-managed sessions should be clearly scoped.

10.6 Support both contexts

Handle launching:

* inside tmux
* outside tmux

These are different operational states and must be treated honestly.

⸻

11. Config rules

The app should load config from files like:

* config.yaml
* hosts.yaml
* clusters.yaml
* projects.yaml
* tools.yaml
* workspaces.yaml

Agents must:

* keep config schema explicit
* validate config early
* produce actionable errors
* avoid unbounded templating tricks
* keep examples realistic and minimal

Config should express:

* hosts
* clusters
* projects
* services
* tools
* workspace templates
* key overrides
* app/tmux/ui settings

Do not smuggle runtime state into config files.

⸻

12. Runtime state rules

Runtime state includes:

* workspace records
* workspace-to-tmux bindings
* recent items
* favorites
* pane bindings
* app metadata

Agents must:

* persist runtime state separately from config
* write migrations if using SQLite
* keep schema small and comprehensible
* treat runtime state as repairable

Do not overengineer the state layer early.

⸻

13. Tool adapter rules

Tool adapters represent launchable tools like:

* shell
* ssh
* k9s
* btop
* lazydocker
* nvim
* codex
* cursor-cli
* openclaw
* arbitrary commands

Agents must:

* model tool adapters declaratively where possible
* allow context-aware command rendering
* distinguish interactive vs non-interactive tools
* keep command generation safe
* surface missing binary errors clearly

Agents must not:

* hardcode too many special cases into the UI
* make tool launch logic depend on fragile screen scraping
* assume every tool is full-screen or every tool is passive

⸻

14. Workspace rules

Workspace is the core abstraction.

A workspace binds:

* a logical operator context
* one or more targets
* a template/layout
* tmux session/window/pane state
* recent/favorite metadata

Agents must support:

* create workspace from template
* resume workspace
* inspect workspace state
* rebuild or repair bindings when possible
* attach to underlying tmux session/window/pane

Agents must keep:

* workspace logic out of UI components
* naming deterministic
* state transitions explicit

⸻

15. Action model rules

User intent should be represented as actions, not scattered ad hoc handlers.

Examples:

* OpenWorkspace
* ResumeLastWorkspace
* OpenHostShell
* OpenClusterTriage
* RevealPane
* AttachSession
* ReloadConfig
* RunHealthChecks

Agents should:

* centralize action definitions
* keep action execution testable
* avoid stuffing logic directly into key handlers

⸻

16. Health and diagnostics rules

The app must tell the truth about its own broken bones.

Agents should build diagnostics for:

* tmux availability
* config validity
* runtime DB accessibility
* required tool presence in PATH
* stale pane bindings
* orphaned sessions/windows/panes
* invalid target references

Errors must be specific and actionable.

A vague TUI that simply “doesn’t open the thing” is unacceptable.

⸻

17. Logging rules

Use structured logging.

Log:

* startup
* config loading
* workspace creation/resume
* tmux operations
* tool launches
* recoverable errors
* state mismatches
* config reloads

Do not:

* dump secrets
* capture arbitrary pane contents into logs by default
* spam low-value repetitive logs

Logs should help a human debug reality, not narrate every heartbeat of the machine.

⸻

18. Security rules

Agents must be careful with command generation and execution.

Required:

* avoid unsafe shell interpolation
* validate templated command inputs
* respect user SSH config
* avoid storing secrets in runtime state when possible
* think carefully before capturing terminal output or environment data

Where possible, prefer structured command assembly over raw shell concatenation.

⸻

19. Testing rules

Every meaningful change should leave testable evidence behind.

Unit test targets

* config loading
* config validation
* template rendering
* tmux output parsing
* state transitions
* workspace resolution
* action dispatch

Integration test targets

* tmux session creation
* layout application
* workspace resume
* pane binding reconciliation

Test guidance

* use testdata/
* test real tmux flows where practical
* keep mocks minimal and honest
* avoid mocking away the entire product

⸻

20. Code style rules

General

* prefer small, focused files
* prefer explicit types
* return rich errors
* wrap errors with context
* avoid giant god structs
* avoid unnecessary interfaces

Interfaces

Create interfaces only when:

* there are at least two meaningful implementations, or
* a boundary genuinely benefits from one

Do not make interfaces pre-emptively “for testability” unless the tests actually need them.

Concurrency

Use concurrency sparingly and intentionally. Most of this app is orchestration and state management, not a benchmark for how many goroutines can scream at once.

⸻

21. Documentation rules

When agents make meaningful architectural changes, update:

* README.md
* SPEC.md
* sample config
* package docs where appropriate

Keep docs aligned with reality

Do not document features that do not exist.
Do not leave stale command examples after refactors.

The repo should not read like a prophecy written by a liar.

⸻

22. Preferred implementation order

Unless instructed otherwise, agents should work in this sequence:

1. config loading and validation
2. tmux adapter
3. runtime state store
4. workspace service
5. minimal TUI shell
6. command palette
7. workspace open/resume flow
8. session inspector
9. target registries
10. health checks
11. polish and docs

Do not jump to cosmetic UI flourishes before the tmux/workspace spine exists.

⸻

23. Change discipline

For each meaningful change, agents should:

1. state what changed
2. explain why
3. list files touched
4. note tradeoffs
5. note follow-up work if relevant

If producing commit messages, keep them crisp and technical.

Examples:

* feat(config): add initial yaml loaders for hosts, clusters, projects, and tools
* feat(tmux): add session and pane inspection adapter
* feat(workspaces): create resume flow backed by sqlite bindings
* feat(ui): add home screen and command palette shell
* fix(state): reconcile stale pane bindings on workspace resume

⸻

24. Phase guidance

Phase 1 focus

Agents should prioritize the MVP:

* config loaders
* tmux adapter
* runtime state
* workspace templates
* open/resume flows
* basic Bubble Tea shell
* command palette
* session inspector
* core adapters: shell, ssh, k9s, arbitrary command

Defer unless explicitly requested

* plugin systems
* web UI
* embedded terminal emulation
* advanced automation
* multi-user/distributed sync
* agentic orchestration layers

⸻

25. What good looks like

A good contribution makes the system:

* more deterministic
* more observable
* more composable
* easier to resume and repair
* easier to understand by reading the code

A bad contribution makes the system:

* more magical
* more fragile
* more coupled
* more dependent on hidden side effects
* more likely to break inside tmux

⸻

26. What to do when uncertain

If uncertain, prefer:

1. simpler architecture
2. clearer state model
3. explicit error handling
4. tmux-backed execution
5. thin UI / thicker services
6. fewer abstractions

When forced to choose between “cool” and “repairable,” choose repairable.

⸻

27. Final directive

Build the right version of this project.

The wrong version tries to impersonate a terminal emulator, buries operator intent under abstractions, and collapses into a swamp of cursed edge cases.

The right version stands on tmux, models workspaces cleanly, remembers context, tells the truth about failure, and lets a homelab operator move through their infrastructure like they finally have a bridge instead of a box of wires.
