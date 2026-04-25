package templates

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

// MarshalCanonicalJSON encodes IR with stable map key ordering for hashing and interchange tests.
func MarshalCanonicalJSON(ir *IR) ([]byte, error) {
	if ir == nil {
		return nil, fmt.Errorf("templates: nil IR")
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(jsonStableWrapper{IR: ir}); err != nil {
		return nil, err
	}
	// Encoder adds trailing newline
	b := bytes.TrimSpace(buf.Bytes())
	return b, nil
}

// UnmarshalCanonicalJSON loads IR from DB or export.
func UnmarshalCanonicalJSON(data []byte) (*IR, error) {
	var ir IR
	if err := json.Unmarshal(data, &ir); err != nil {
		return nil, fmt.Errorf("templates: canonical json: %w", err)
	}
	return &ir, nil
}

// jsonStableWrapper mirrors IR but emits sorted maps for canonical output.
type jsonStableWrapper struct {
	*IR
}

func (w jsonStableWrapper) MarshalJSON() ([]byte, error) {
	if w.IR == nil {
		return []byte("null"), nil
	}
	type pane struct {
		Tool       string            `json:"tool,omitempty"`
		Command    string            `json:"command,omitempty"`
		TargetRef  string            `json:"target_ref,omitempty"`
		Target     string            `json:"target,omitempty"`
		Split      string            `json:"split,omitempty"`
		Size       string            `json:"size,omitempty"`
		WorkingDir string            `json:"cwd,omitempty"`
		Env        []kv              `json:"env,omitempty"`
	}
	type window struct {
		Name  string `json:"name"`
		Focus bool   `json:"focus,omitempty"`
		Panes []pane `json:"panes"`
	}
	out := struct {
		SchemaVersion int    `json:"schema_version"`
		ID            string `json:"id"`
		Label         string `json:"label"`
		Description   string `json:"description,omitempty"`
		Tags          []string `json:"tags,omitempty"`
		TargetKinds   []string `json:"target_kinds"`
		Variables     []kv     `json:"variables,omitempty"`
		Windows       []window `json:"windows"`
		Metadata      []kv     `json:"metadata,omitempty"`
	}{
		SchemaVersion: w.SchemaVersion,
		ID:            w.ID,
		Label:         w.Label,
		Description:   w.Description,
		Tags:          w.Tags,
		TargetKinds:   w.TargetKinds,
		Variables:     sortedKV(w.Variables),
		Metadata:      sortedKV(w.Metadata),
	}
	for _, win := range w.Windows {
		wj := window{Name: win.Name, Focus: win.Focus, Panes: nil}
		for _, p := range win.Panes {
			wj.Panes = append(wj.Panes, pane{
				Tool: p.Tool, Command: p.Command, TargetRef: p.TargetRef, Target: p.Target,
				Split: p.Split, Size: p.Size, WorkingDir: p.WorkingDir, Env: sortedKV(p.Env),
			})
		}
		out.Windows = append(out.Windows, wj)
	}
	return json.Marshal(out)
}

type kv struct{ K, V string }

func sortedKV(m map[string]string) []kv {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]kv, 0, len(keys))
	for _, k := range keys {
		out = append(out, kv{K: k, V: m[k]})
	}
	return out
}
