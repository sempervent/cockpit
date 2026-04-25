package templates

import (
	"encoding/json"
	"fmt"
	"sort"
)

// wireIR is the canonical JSON shape stored in SQLite (sorted map keys as []kv).
type wireIR struct {
	SchemaVersion int         `json:"schema_version"`
	ID            string      `json:"id"`
	Label         string      `json:"label"`
	Description   string      `json:"description,omitempty"`
	Tags          []string    `json:"tags,omitempty"`
	TargetKinds   []string    `json:"target_kinds"`
	Variables     []wireKV    `json:"variables,omitempty"`
	Windows       []wireWin   `json:"windows"`
	Metadata      []wireKV    `json:"metadata,omitempty"`
}

type wireWin struct {
	Name  string     `json:"name"`
	Focus bool       `json:"focus,omitempty"`
	Panes []wirePane `json:"panes"`
}

type wirePane struct {
	Tool       string     `json:"tool,omitempty"`
	Command    string     `json:"command,omitempty"`
	TargetRef  string     `json:"target_ref,omitempty"`
	Target     string     `json:"target,omitempty"`
	Split      string     `json:"split,omitempty"`
	Size       string     `json:"size,omitempty"`
	WorkingDir string     `json:"cwd,omitempty"`
	Env        []wireKV   `json:"env,omitempty"`
}

type wireKV struct {
	K string `json:"k"`
	V string `json:"v"`
}

func mapsToWire(m map[string]string) []wireKV {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]wireKV, 0, len(keys))
	for _, k := range keys {
		out = append(out, wireKV{K: k, V: m[k]})
	}
	return out
}

func wireToMap(w []wireKV) map[string]string {
	if len(w) == 0 {
		return nil
	}
	m := make(map[string]string, len(w))
	for _, kv := range w {
		if kv.K == "" {
			continue
		}
		m[kv.K] = kv.V
	}
	return m
}

func irToWire(ir *IR) wireIR {
	w := wireIR{
		SchemaVersion: ir.SchemaVersion,
		ID:            ir.ID,
		Label:         ir.Label,
		Description:   ir.Description,
		Tags:          ir.Tags,
		TargetKinds:   ir.TargetKinds,
		Variables:     mapsToWire(ir.Variables),
		Metadata:      mapsToWire(ir.Metadata),
	}
	for _, win := range ir.Windows {
		ww := wireWin{Name: win.Name, Focus: win.Focus}
		for _, p := range win.Panes {
			ww.Panes = append(ww.Panes, wirePane{
				Tool: p.Tool, Command: p.Command, TargetRef: p.TargetRef, Target: p.Target,
				Split: p.Split, Size: p.Size, WorkingDir: p.WorkingDir, Env: mapsToWire(p.Env),
			})
		}
		w.Windows = append(w.Windows, ww)
	}
	return w
}

func wireToIR(w *wireIR) *IR {
	ir := &IR{
		SchemaVersion: w.SchemaVersion,
		ID:            w.ID,
		Label:         w.Label,
		Description:   w.Description,
		Tags:          append([]string(nil), w.Tags...),
		TargetKinds:   append([]string(nil), w.TargetKinds...),
		Variables:     wireToMap(w.Variables),
		Metadata:      wireToMap(w.Metadata),
	}
	for _, win := range w.Windows {
		wir := WindowIR{Name: win.Name, Focus: win.Focus, Panes: nil}
		for _, p := range win.Panes {
			wir.Panes = append(wir.Panes, PaneIR{
				Tool: p.Tool, Command: p.Command, TargetRef: p.TargetRef, Target: p.Target,
				Split: p.Split, Size: p.Size, WorkingDir: p.WorkingDir, Env: wireToMap(p.Env),
			})
		}
		ir.Windows = append(ir.Windows, wir)
	}
	return ir
}

// MarshalCanonicalJSON encodes IR for SQLite and hashing.
func MarshalCanonicalJSON(ir *IR) ([]byte, error) {
	if ir == nil {
		return nil, fmt.Errorf("templates: nil IR")
	}
	return json.Marshal(irToWire(ir))
}

// UnmarshalCanonicalJSON loads IR from persisted canonical JSON.
func UnmarshalCanonicalJSON(data []byte) (*IR, error) {
	var w wireIR
	if err := json.Unmarshal(data, &w); err != nil {
		return nil, fmt.Errorf("templates: canonical json: %w", err)
	}
	return wireToIR(&w), nil
}
