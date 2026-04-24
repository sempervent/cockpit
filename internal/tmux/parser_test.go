package tmux

import (
	"reflect"
	"testing"
)

func TestParseListSessionsOutput(t *testing.T) {
	in := "2\tdev\t0\n" +
		"3\tspec-test\t1\n" +
		"$0\t$1\t$2\n"
	sess, err := ParseListSessionsOutput(in)
	if err != nil {
		t.Fatal(err)
	}
	want := []SessionInfo{
		{ID: "2", Name: "dev", Attached: false},
		{ID: "3", Name: "spec-test", Attached: true},
		{ID: "$0", Name: "$1", Attached: false},
	}
	if !reflect.DeepEqual(sess, want) {
		t.Fatalf("got %#v, want %#v", sess, want)
	}
}

func TestParseListPanesOutput(t *testing.T) {
	in := "%0\t0\t0\tmain\t\tksh\n" +
		"%1\t1\t0\tmain\t\tsleep\n"
	p, err := ParseListPanesOutput(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 2 || p[0].PaneID != "%0" || p[1].CurrentCommand != "sleep" {
		t.Fatalf("unexpected: %#v", p)
	}
}

func TestParseTmuxVersion(t *testing.T) {
	if s := ParseTmuxVersion("tmux 3.4"); s != "3.4" {
		t.Errorf("got %q", s)
	}
}

func TestParseListSessionsEmpty(t *testing.T) {
	s, err := ParseListSessionsOutput("   \n  ")
	if err != nil {
		t.Fatal(err)
	}
	if s != nil && len(s) != 0 {
		t.Errorf("expected empty, got %d", len(s))
	}
}

func TestParseListWindowsOutput(t *testing.T) {
	const in = "@0\t0\tk9s\n@1\t1\tshell\n"
	w, err := ParseListWindowsOutput(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(w) != 2 || w[0].Name != "k9s" {
		t.Fatalf("got %#v", w)
	}
}
