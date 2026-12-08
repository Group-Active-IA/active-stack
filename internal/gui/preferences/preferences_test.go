package preferences

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/backup"
)

func TestPreferencesSaveValidValuesWithRestorePoint(t *testing.T) {
	home := t.TempDir()
	s := New(home, []string{"claude", "codex"})
	if got, err := s.Load(); err != nil || got != (Values{}) {
		t.Fatalf("initial values: %+v, %v", got, err)
	}
	first := Values{Agent: "claude", Model: "sonnet"}
	if err := s.Save(first); err != nil {
		t.Fatal(err)
	}
	reopened := New(home, []string{"claude", "codex"})
	if got, err := reopened.Load(); err != nil || got != first || reopened.Model("codex") != "" {
		t.Fatalf("reopened: %+v, %v", got, err)
	}
	if err := s.Save(Values{Agent: "codex", Model: "sonnet"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unsupported model accepted: %v", err)
	}
	if err := s.Save(Values{Agent: "claude", Model: "--dangerously-skip-permissions"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("argument accepted: %v", err)
	}
	if err := s.Save(Values{Agent: "codex"}); err != nil {
		t.Fatal(err)
	}
	restore, err := backup.NewOperations(home).List()
	if err != nil || len(restore) < 2 {
		t.Fatalf("restore points: %d, %v", len(restore), err)
	}
}

func TestPreferencesRejectLinkedLocation(t *testing.T) {
	home, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(home, ".active-stack")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	s := New(home, []string{"claude"})
	if err := s.Save(Values{Agent: "claude"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("linked preference accepted: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outside, "gui-preferences.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("external file: %v", err)
	}
}

func TestPreferencesForgetAModelTheAgentNoLongerOffers(t *testing.T) {
	home := t.TempDir()
	s := New(home, []string{"claude"})
	if err := s.Save(Values{Agent: "claude", Model: "haiku"}); err != nil {
		t.Fatal(err)
	}
	ReportModels("claude", []string{"opus", "sonnet"}, nil)
	t.Cleanup(func() { ReportModels("claude", nil, nil) })
	if got, err := s.Load(); err != nil || got != (Values{Agent: "claude"}) {
		t.Fatalf("values = %+v, %v", got, err)
	}
	if s.Model("claude") != "" {
		t.Fatal("a retired model was still offered as the default")
	}
}
