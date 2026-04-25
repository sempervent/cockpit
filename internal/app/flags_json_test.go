package app

import "testing"

func TestParseJSONFlag(t *testing.T) {
	r, j := ParseJSONFlag([]string{"doctor", "--json"})
	if j != true || len(r) != 1 || r[0] != "doctor" {
		t.Fatalf("got %v %v", r, j)
	}
	r2, j2 := ParseJSONFlag([]string{"--json", "workspace", "list"})
	if !j2 || len(r2) != 2 {
		t.Fatalf("got %v", r2)
	}
}
