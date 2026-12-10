package preferences

import "testing"

func TestProjectChatDefaultsToHooksOnUnconfirmed(t *testing.T) {
	s := New(t.TempDir(), []string{"claude"})
	got, err := s.ProjectChat("p1")
	if err != nil || !got.HooksEnabled() || got.HooksConfirmed {
		t.Fatalf("default = %+v, %v", got, err)
	}
}

func TestProjectChatIsKeptPerProject(t *testing.T) {
	home := t.TempDir()
	s := New(home, []string{"claude"})
	off := false
	if err := s.SaveProjectChat("p1", ProjectChat{Hooks: &off, HooksConfirmed: true}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveProjectChat("p2", ProjectChat{HooksConfirmed: true}); err != nil {
		t.Fatal(err)
	}
	again := New(home, []string{"claude"})
	p1, _ := again.ProjectChat("p1")
	p2, _ := again.ProjectChat("p2")
	p3, _ := again.ProjectChat("p3")
	if p1.HooksEnabled() || !p1.HooksConfirmed || !p2.HooksEnabled() || !p2.HooksConfirmed || p3.HooksConfirmed {
		t.Fatalf("p1=%+v p2=%+v p3=%+v", p1, p2, p3)
	}
}

func TestProjectChatRejectsBadProjectIDs(t *testing.T) {
	s := New(t.TempDir(), nil)
	for _, id := range []string{"", "a\nb", string(make([]byte, 300))} {
		if err := s.SaveProjectChat(id, ProjectChat{}); err == nil {
			t.Errorf("%q accepted", id)
		}
	}
}

func TestNilStoreMeansNoProjectChoices(t *testing.T) {
	var s *Store
	if got, err := s.ProjectChat("p"); err == nil && got.HooksEnabled() {
		t.Fatal("a missing store must not enable hooks")
	}
}
