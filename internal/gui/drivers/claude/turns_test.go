package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func wire(t *testing.T, line string) wireEvent {
	t.Helper()
	var e wireEvent
	if err := json.Unmarshal([]byte(line), &e); err != nil {
		t.Fatal(err)
	}
	return e
}

func eventTypes(s *conversation) []string {
	var types []string
	for len(s.events) > 0 {
		types = append(types, (<-s.events).Type)
	}
	return types
}

const resultLine = `{"type":"result","subtype":"success"}`

func TestFollowUpTurnAfterABackgroundTaskCompletes(t *testing.T) {
	s, p, _ := fixture(t)
	p.turn = false
	if !p.decode(s, wire(t, `{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"listo"}]}}`)) ||
		!p.decode(s, wire(t, resultLine)) {
		t.Fatal("the follow-up turn closed the chat")
	}
	got := strings.Join(eventTypes(s), " ")
	if got != "turn.started assistant.completed turn.completed" {
		t.Fatalf("events = %s", got)
	}
}

func TestSubagentMessagesDoNotOpenATurn(t *testing.T) {
	s, p, _ := fixture(t)
	p.turn = false
	p.decode(s, wire(t, `{"type":"assistant","parent_tool_use_id":"toolu_1","message":{"id":"m2","content":[{"type":"text","text":"x"}]}}`))
	if p.turn {
		t.Fatal("a subagent message opened a turn")
	}
	if !p.decode(s, wire(t, resultLine)) {
		t.Fatal("a result without a turn closed the chat")
	}
}

func TestPermissionRequestAfterTheTurnShowsACard(t *testing.T) {
	s, p, _ := fixture(t)
	p.turn = false
	if !p.decode(s, request(t, "bg", "Bash", `{"command":"find . -name x"}`)) {
		t.Fatal("a background permission request closed the chat")
	}
	got := strings.Join(eventTypes(s), " ")
	if got != "turn.started approval.requested" || p.pending == nil {
		t.Fatalf("events = %s", got)
	}
}

func TestResultWithAWaitingCardDeniesItAndKeepsTheChat(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, request(t, "a1", "Bash", `{"command":"git branch x"}`))
	p.decode(s, request(t, "a2", "Bash", `{"command":"git branch y"}`))
	eventTypes(s)
	if !p.decode(s, wire(t, resultLine)) {
		t.Fatal("a result with cards waiting closed the chat")
	}
	if p.pending != nil || len(p.waiting) != 0 || p.turn {
		t.Fatalf("pending = %v waiting = %d", p.pending, len(p.waiting))
	}
	expectDecision(t, s, drivers.Deny)
	expectDecision(t, s, drivers.Deny)
}

func TestPlanFileIsAllowedBeforeThePlansFolderExists(t *testing.T) {
	s, p, _ := fixture(t)
	claudeDir := filepath.Join(t.TempDir(), ".claude")
	if err := os.MkdirAll(claudeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	plans := filepath.Join(claudeDir, "plans")
	prev := plansDirFunc
	plansDirFunc = func() string { return plans }
	t.Cleanup(func() { plansDirFunc = prev })
	s.mode = "plan"
	file := filepath.Join(plans, "nuevo.md")
	p.decode(s, request(t, "w", "Write", `{"file_path":`+quote(file)+`,"content":"# plan"}`))
	expectDecision(t, s, drivers.Allow)

	// The CLI reads the plan from that file: ExitPlanMode may arrive without it.
	if err := os.MkdirAll(plans, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("# plan del archivo"), 0o600); err != nil {
		t.Fatal(err)
	}
	eventTypes(s)
	p.decode(s, request(t, "x", "ExitPlanMode", `{}`))
	got := (<-s.events).Approval
	if got == nil || got.Kind != drivers.KindPlan || got.Plan != "# plan del archivo" {
		t.Fatalf("approval = %+v", got)
	}
}

func TestPlansFolderLinkedOutsideIsRefused(t *testing.T) {
	s, p, _ := fixture(t)
	claudeDir := filepath.Join(t.TempDir(), ".claude")
	if err := os.MkdirAll(claudeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	plans := filepath.Join(claudeDir, "plans")
	if err := os.Symlink(t.TempDir(), plans); err != nil {
		t.Skip("symlinks unavailable")
	}
	prev := plansDirFunc
	plansDirFunc = func() string { return plans }
	t.Cleanup(func() { plansDirFunc = prev })
	s.mode = "plan"
	p.decode(s, request(t, "w", "Write", `{"file_path":`+quote(filepath.Join(plans, "a.md"))+`,"content":"x"}`))
	if len(s.write) != 0 && strings.Contains(jsonOf(<-s.write), `"allow"`) {
		t.Fatal("linked plans folder allowed")
	}
}

// A follow-up turn starts with the message itself: without its id, the partial
// text and the final one would show as two messages.
func TestStreamedFollowUpTurnKeepsTheMessageID(t *testing.T) {
	s, p, _ := fixture(t)
	p.turn = false
	for _, line := range []string{
		`{"type":"stream_event","event":{"type":"message_start","message":{"id":"m9"}}}`,
		`{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"listo"}}}`,
		`{"type":"assistant","message":{"id":"m9","content":[{"type":"text","text":"listo"}]}}`,
		resultLine,
	} {
		if !p.decode(s, wire(t, line)) {
			t.Fatal("the chat closed")
		}
	}
	var partial, final string
	var types []string
	for len(s.events) > 0 {
		e := <-s.events
		types = append(types, e.Type)
		switch e.Type {
		case "assistant.delta":
			partial = e.ID
		case "assistant.completed":
			final = e.ID
		}
	}
	if partial == "" || partial != final || types[0] != "turn.started" {
		t.Fatalf("partial = %q final = %q events = %v", partial, final, types)
	}
}
