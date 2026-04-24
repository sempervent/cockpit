package tmux

import "testing"

func TestIsBlackframeManagedSession(t *testing.T) {
	if !IsBlackframeManagedSession("blackframe-abc--h--1", "blackframe") {
		t.Fatal("expected managed")
	}
	if IsBlackframeManagedSession("blackframe", "blackframe") {
		t.Fatal("bare prefix is not a workspace session")
	}
	if IsBlackframeManagedSession("other-foo", "blackframe") {
		t.Fatal("other prefix")
	}
}

func TestLiveSession_PaneIDSet(t *testing.T) {
	s := LiveSession{Windows: []LiveWindow{{
		Panes: []PaneInfo{{PaneID: "%0"}, {PaneID: "%1"}},
	}}}
	if n := s.TotalPanes(); n != 2 {
		t.Fatalf("n=%d", n)
	}
	if len(s.PaneIDSet()) != 2 {
		t.Fatalf("set")
	}
}
