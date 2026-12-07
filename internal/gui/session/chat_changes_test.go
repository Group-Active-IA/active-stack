package session

import "testing"

func TestParseGitStatus(t *testing.T) {
	out := " M a.txt\x00?? b.txt\x00R  new.txt\x00old.txt\x00A  c.txt\x00 D d.txt\x00UU e.txt\x00"
	got := parseGitStatus(out)
	want := []ChatChange{{"modified", "a.txt"}, {"untracked", "b.txt"}, {"renamed", "new.txt"}, {"added", "c.txt"}, {"deleted", "d.txt"}, {"conflict", "e.txt"}}
	if !got.Available || got.Truncated || len(got.Changes) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got.Changes[i] != want[i] {
			t.Fatalf("[%d] = %+v, want %+v", i, got.Changes[i], want[i])
		}
	}
}

func TestParseGitStatusCapsTheList(t *testing.T) {
	var out string
	for i := 0; i < maxChangeEntries+5; i++ {
		out += " M f\x00"
	}
	got := parseGitStatus(out)
	if len(got.Changes) != maxChangeEntries || !got.Truncated {
		t.Fatalf("len=%d truncated=%v", len(got.Changes), got.Truncated)
	}
}
