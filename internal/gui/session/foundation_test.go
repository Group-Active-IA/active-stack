package session

import (
	"reflect"
	"testing"
)

func TestFoundationPromptArgumentsKeepTheRequestInOneArgument(t *testing.T) {
	for _, row := range []struct {
		agent, prompt string
		argv          []string
	}{
		{"claude", "/active-orchestrator team", []string{"/active-orchestrator team"}},
		{"codex", "$active-orchestrator team", []string{"$active-orchestrator team"}},
		{"opencode", "/active-orchestrator:team", []string{"--prompt", "/active-orchestrator:team"}},
	} {
		actual, err := foundationPromptArgs(row.agent, row.prompt)
		if err != nil || !reflect.DeepEqual(actual, row.argv) {
			t.Fatalf("%s: %v %v", row.agent, actual, err)
		}
	}
	if _, err := foundationPromptArgs("claude", "--print"); err == nil {
		t.Fatal("a flag was accepted as an initial prompt")
	}
	if _, err := foundationPromptArgs("antigravity", "/active-orchestrator:team"); err == nil {
		t.Fatal("desktop launcher was accepted")
	}
}
