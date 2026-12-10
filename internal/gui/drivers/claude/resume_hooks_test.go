package claude

import (
	"encoding/json"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"slices"
	"testing"
)

const resumeUUID = "0b8a2c1e-6f3d-4a5b-9c7e-123456789abc"

func TestConversationIsNotPersistedUnlessAsked(t *testing.T) {
	if !slices.Contains(arguments(true, "", nil, true), "--no-session-persistence") {
		t.Fatal("default must not persist the conversation")
	}
	args := buildArguments(true, "", nil, true, launchOptions{persist: true})
	if slices.Contains(args, "--no-session-persistence") || slices.Contains(args, "--resume") {
		t.Fatalf("args = %v", args)
	}
}

func TestResumeUsesTheSessionIDAndImpliesPersistence(t *testing.T) {
	args := buildArguments(true, "", nil, true, launchOptions{persist: true, resumeID: resumeUUID})
	if got := flagValue(t, args, "--resume"); got != resumeUUID {
		t.Fatalf("resume = %q", got)
	}
	if slices.Contains(args, "--no-session-persistence") {
		t.Fatal("a resumed conversation must be saved")
	}
	// A malformed id is never passed to the CLI.
	args = buildArguments(true, "", nil, true, launchOptions{persist: true, resumeID: "--evil"})
	if slices.Contains(args, "--resume") || slices.Contains(args, "--evil") {
		t.Fatalf("args = %v", args)
	}
}

func TestHooksAndLocalSettingsLoadOnlyWhenEnabled(t *testing.T) {
	on := buildArguments(true, "", nil, true, launchOptions{hooks: true})
	if got := flagValue(t, on, "--setting-sources"); got != "user,project,local" {
		t.Fatalf("sources = %q", got)
	}
	settings := parseSettings(t, on)
	if settings.DisableAllHooks {
		t.Fatal("hooks must run when enabled")
	}
	// The fixed secret rules and the Edit/Write review stay in force.
	if !slices.Equal(settings.Permissions.Ask, []string{"Edit", "Write"}) || !slices.Contains(settings.Permissions.Deny, "Read(**/.env)") {
		t.Fatalf("settings = %+v", settings)
	}
	off := arguments(true, "", nil, true)
	if got := flagValue(t, off, "--setting-sources"); got != "user,project" || !parseSettings(t, off).DisableAllHooks {
		t.Fatal("disabled keeps the current behaviour")
	}
}

func TestInitReportsTheAgentSessionID(t *testing.T) {
	for id, want := range map[string]string{resumeUUID: resumeUUID, "../../etc": ""} {
		s := &conversation{events: make(chan drivers.Event, 8), cancel: func() {}}
		p := protocolState{seen: map[string]bool{}}
		var e wireEvent
		raw := `{"type":"system","subtype":"init","session_id":"` + id + `","slash_commands":["init"]}`
		if err := json.Unmarshal([]byte(raw), &e); err != nil || !p.decode(s, e) {
			t.Fatal(err)
		}
		if got := <-s.events; got.Type != "session.commands" || got.AgentSessionID != want {
			t.Fatalf("event = %+v", got)
		}
	}
}
