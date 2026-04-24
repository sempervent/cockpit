package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoadDirExamples(t *testing.T) {
	_, thisFile, _, _ := runtime.Caller(0)
	repo := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))
	dir := filepath.Join(repo, "configs", "examples")
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("stat %s: %v", dir, err)
	}
	b, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	if b.Global.Tmux.SessionPrefix != "blackframe" {
		t.Errorf("default session prefix: got %q", b.Global.Tmux.SessionPrefix)
	}
	if v := Validate(b); v != nil {
		t.Fatalf("Validate: %v", v)
	}
}

func TestLoadDirMissingConfig(t *testing.T) {
	d := t.TempDir()
	_, err := LoadDir(d)
	if err == nil {
		t.Fatal("expected error for empty dir")
	}
}
