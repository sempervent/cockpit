package health

import (
	"context"
	"encoding/json"
	"testing"
)

func TestGatherDoctor_jsonShape(t *testing.T) {
	r, d := (Ctx{ConfigDir: t.TempDir(), Tmux: nil, WithConsistency: false}).GatherDoctor(context.Background())
	_ = r
	if d == nil {
		t.Fatal("nil data")
	}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if out["command"] != "doctor" {
		t.Fatalf("command: %v", out["command"])
	}
}
