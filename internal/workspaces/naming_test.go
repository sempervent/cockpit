package workspaces

import "testing"

func TestBuildBaseWorkspaceID(t *testing.T) {
	s := BuildBaseWorkspaceID("cluster-triage", "cluster", "homelab")
	if s == "" {
		t.Fatal("empty id")
	}
}

func TestSessionName(t *testing.T) {
	if s := SessionName("blackframe", "x-y"); s != "blackframe-x-y" {
		t.Fatalf("got %q", s)
	}
}
