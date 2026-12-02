package session

import (
	"os"
	"slices"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
)

func TestTerminalUsesSavedModelOnlyForMatchingAgent(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	manager := NewManager(workspaceResolver{t.TempDir()}, []Program{{ID: "claude", Bin: bin}, {ID: "codex", Bin: bin}})
	t.Cleanup(manager.Close)
	prefs := preferences.New(t.TempDir(), []string{"claude", "codex"})
	if err := prefs.Save(preferences.Values{Agent: "claude", Model: "sonnet"}); err != nil {
		t.Fatal(err)
	}
	manager.ConfigurePreferences(prefs)
	captured := make(chan []string, 2)
	manager.startProcess = func(_ string, args []string, _ string, _, _ uint16) (process, error) {
		captured <- args
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	for _, test := range []struct {
		agent string
		args  []string
	}{{"claude", []string{"--model", "sonnet"}}, {"codex", nil}} {
		out, err := manager.Start("project", test.agent, "SDD")
		if err != nil {
			t.Fatal(err)
		}
		if args := <-captured; !slices.Equal(args, test.args) {
			t.Fatalf("args for %s = %v", test.agent, args)
		}
		if err := manager.Stop(out.ID); err != nil {
			t.Fatal(err)
		}
	}
}
