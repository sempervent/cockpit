package models

// Bundle is the full declarative configuration set loaded from a directory of YAML files.
type Bundle struct {
	ConfigDir string
	Global    Global
	Hosts     []Host
	Clusters  []Cluster
	Projects  []Project
	Tools     []Tool
	Templates []WorkspaceTemplate
}

// Global is the contents of config.yaml (app, UI, tmux, keys).
type Global struct {
	App  App  `yaml:"app"`
	UI   UI   `yaml:"ui"`
	Tmux Tmux `yaml:"tmux"`
	Keys Keys `yaml:"keys"`
}

// App holds application-level settings.
type App struct {
	DefaultShell           string `yaml:"default_shell"`
	StateDB                string `yaml:"state_db"`
	LogFile                string `yaml:"log_file"`
	PreferTmuxControlMode  bool   `yaml:"prefer_tmux_control_mode"`
}

// UI holds TUI presentation settings.
type UI struct {
	Theme                   string `yaml:"theme"`
	ShowIcons               *bool  `yaml:"show_icons"`
	ConfirmDestructiveActions *bool  `yaml:"confirm_destructive_actions"`
}

// Tmux holds global tmux-related defaults.
type Tmux struct {
	SessionPrefix         string `yaml:"session_prefix"`
	SocketName            string `yaml:"socket_name"`
	PreferCurrentClient   *bool  `yaml:"prefer_current_client"`
	CreateDetachedByDefault *bool  `yaml:"create_detached_by_default"`
}

// Keys holds default keybinding hints (all remappable; values are not enforced by this layer).
type Keys struct {
	Palette string `yaml:"palette"`
	Search  string `yaml:"search"`
	Help    string `yaml:"help"`
}

// Host is a host registry entry.
type Host struct {
	ID     string   `yaml:"id"`
	Label  string   `yaml:"label"`
	SSH    string   `yaml:"ssh"`
	Tags   []string `yaml:"tags"`
	Notes  string   `yaml:"notes"`
	Env    string   `yaml:"env"`
}

// Cluster is a cluster registry entry.
type Cluster struct {
	ID               string   `yaml:"id"`
	Label            string   `yaml:"label"`
	KubeContext      string   `yaml:"kube_context"`
	DefaultNamespace string   `yaml:"default_namespace"`
	Tags             []string `yaml:"tags"`
	Notes            string   `yaml:"notes"`
}

// Project is a project or repo context entry.
type Project struct {
	ID    string   `yaml:"id"`
	Label string   `yaml:"label"`
	Path  string   `yaml:"path"`
	Tags  []string `yaml:"tags"`
	Notes string   `yaml:"notes"`
}

// Tool is a tool adapter definition.
type Tool struct {
	ID           string   `yaml:"id"`
	Label        string   `yaml:"label"`
	Kind         string   `yaml:"kind"`
	Command      string   `yaml:"command"`
	Interactive  *bool    `yaml:"interactive"`
	RequiresType string   `yaml:"requires_target_type"`
	Env          []string `yaml:"env"`
	Tags         []string `yaml:"tags"`
	Notes        string   `yaml:"notes"`
}

// WorkspacesFile is the top-level shape of workspaces.yaml.
type WorkspacesFile struct {
	Templates []WorkspaceTemplate `yaml:"templates"`
}

// WorkspaceTemplate is a template for creating a workspace and tmux layout.
type WorkspaceTemplate struct {
	ID          string            `yaml:"id"`
	Label       string            `yaml:"label"`
	Description string            `yaml:"description"`
	Tags        []string          `yaml:"tags"`
	TargetTypes []string          `yaml:"target_types"`
	Windows     []WindowTemplate  `yaml:"windows"`
	Variables   map[string]string `yaml:"variables"`
}

// WindowTemplate describes a tmux window in a template.
type WindowTemplate struct {
	Name  string         `yaml:"name"`
	Focus *bool          `yaml:"focus"`
	Panes []PaneTemplate `yaml:"panes"`
}

// PaneTemplate describes a pane in a window template.
type PaneTemplate struct {
	Tool      string `yaml:"tool"`
	Command   string `yaml:"command"`
	// TargetRef and Target both appear in the spec: prefer target_ref, else target (e.g. "{{ .Cluster }}").
	TargetRef  string            `yaml:"target_ref"`
	Target     string            `yaml:"target"`
	Split      string            `yaml:"split"`
	Size       string            `yaml:"size"`
	WorkingDir string            `yaml:"cwd"`
	Env        map[string]string `yaml:"env,omitempty"`
}
