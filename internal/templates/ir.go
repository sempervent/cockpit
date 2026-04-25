// Package templates defines the normalized Template IR and ingest decoders.
// Multiple file formats decode into this single representation; persistence and planning use only the IR.
package templates

// SchemaVersion is bumped when canonical JSON shape changes meaningfully.
const SchemaVersion = 1

// IR is the normalized workspace template consumed by planning and execution.
type IR struct {
	SchemaVersion int               `json:"schema_version"`
	ID            string            `json:"id"`
	Label         string            `json:"label"`
	Description   string            `json:"description,omitempty"`
	Tags          []string          `json:"tags,omitempty"`
	TargetKinds   []string          `json:"target_kinds"` // canonical: host, cluster, project
	Variables     map[string]string `json:"variables,omitempty"`
	Windows       []WindowIR        `json:"windows"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

// WindowIR is one tmux window in the template.
type WindowIR struct {
	Name  string    `json:"name"`
	Focus bool      `json:"focus,omitempty"`
	Panes []PaneIR  `json:"panes"`
}

// PaneIR is one pane in a window (split chain order).
type PaneIR struct {
	Tool       string            `json:"tool,omitempty"`
	Command    string            `json:"command,omitempty"` // override; if non-empty, used instead of registry tool command
	TargetRef  string            `json:"target_ref,omitempty"`
	Target     string            `json:"target,omitempty"`
	Split      string            `json:"split,omitempty"` // canonical: "", "right", "bottom" (first pane must be empty)
	Size       string            `json:"size,omitempty"`
	WorkingDir string            `json:"cwd,omitempty"`
	Env        map[string]string `json:"env,omitempty"`
}

// SourceFormat names an ingest format (informational after import).
type SourceFormat string

const (
	FormatYAML SourceFormat = "yaml"
	FormatJSON SourceFormat = "json"
	FormatTOML SourceFormat = "toml"
	FormatHCL  SourceFormat = "hcl"
)
