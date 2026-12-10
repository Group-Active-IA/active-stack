package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestAssistantEventAfterTheTurnDoesNotEndTheChat(t *testing.T) {
	s, p, _ := fixture(t)
	p.turn = false
	var e wireEvent
	line := `{"type":"assistant","message":{"id":"m1","content":[{"type":"text","text":"terminó la tarea"}]}}`
	if err := json.Unmarshal([]byte(line), &e); err != nil {
		t.Fatal(err)
	}
	if !p.decode(s, e) {
		t.Fatal("a late assistant message closed the chat")
	}
	if got := strings.Join(eventTypes(s), " "); got != "turn.started assistant.completed" {
		t.Fatalf("events = %s", got)
	}
}

func TestWebSearchAcceptsModeAndAShapeDenialIsVisible(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, request(t, "ws", "WebSearch", `{"query":"x","mode":"extended"}`))
	if got := (<-s.events).Approval; got == nil || got.Tool != "WebSearch" {
		t.Fatalf("approval = %+v", got)
	}
	r := request(t, "ws2", "WebSearch", `{"query":"x","surprise":1}`)
	r.Request.ToolUseID = "toolu_1"
	p.decode(s, r)
	expectDecision(t, s, drivers.Deny)
	got := <-s.events
	if got.Type != "tool.result" || !got.Failed || got.ID != "toolu_1" || got.Output == "" {
		t.Fatalf("the denial must be visible: %+v", got)
	}
}

func planFixture(t *testing.T) (*conversation, *protocolState, string) {
	s, p, _ := fixture(t)
	home := t.TempDir()
	plans := filepath.Join(home, ".claude", "plans")
	if err := os.MkdirAll(plans, 0o700); err != nil {
		t.Fatal(err)
	}
	prev := plansDirFunc
	plansDirFunc = func() string { return plans }
	t.Cleanup(func() { plansDirFunc = prev })
	return s, p, plans
}

func TestPlanModeMayWriteItsPlanFileOnly(t *testing.T) {
	s, p, plans := planFixture(t)
	s.mode = "plan"
	ok := filepath.Join(plans, "mi-plan.md")
	p.decode(s, request(t, "p1", "Write", `{"file_path":`+quote(ok)+`,"content":"# plan"}`))
	expectDecision(t, s, drivers.Allow)
	for i, path := range []string{
		filepath.Join(plans, "..", "settings.json"),
		filepath.Join(plans, "x.sh"),
		filepath.Join(plans, "sub", "..", "..", "x.md"),
		filepath.Join(filepath.Dir(plans), "otro.md"),
		filepath.Join(s.directory, "README.md"),
	} {
		p.decode(s, request(t, "q"+string(rune('a'+i)), "Write", `{"file_path":`+quote(path)+`,"content":"x"}`))
		if len(s.write) != 0 {
			if r := <-s.write; strings.Contains(jsonOf(r), `"allow"`) {
				t.Fatalf("%s was allowed", path)
			}
		}
		for len(s.events) > 0 {
			<-s.events
		}
		p.pending, p.waiting = nil, nil
	}
	// Outside plan mode the same file still needs review.
	s.mode = "acceptEdits"
	p.decode(s, request(t, "p2", "Write", `{"file_path":`+quote(ok)+`,"content":"# plan"}`))
	if len(s.write) != 0 && strings.Contains(jsonOf(<-s.write), `"allow"`) {
		t.Fatal("allowed outside plan mode")
	}
}

func TestPlanDirSymlinkEscapeIsRefused(t *testing.T) {
	s, p, plans := planFixture(t)
	s.mode = "plan"
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(plans, "link")); err != nil {
		t.Skip("symlinks unavailable")
	}
	p.decode(s, request(t, "l1", "Write", `{"file_path":`+quote(filepath.Join(plans, "link", "a.md"))+`,"content":"x"}`))
	if len(s.write) != 0 && strings.Contains(jsonOf(<-s.write), `"allow"`) {
		t.Fatal("symlink escape allowed")
	}
}

func TestAlwaysRuleIsNarrowAndShownOnTheCard(t *testing.T) {
	rule := func(cmd string) string {
		r := rememberedRule(&approval{tool: "Bash", kind: drivers.KindTool, input: []byte(`{"command":` + quote(cmd) + `}`)}, drivers.AllowAlways)
		if r == nil {
			return ""
		}
		return ruleText(r)
	}
	for cmd, want := range map[string]string{
		"git status":              "Bash(git status:*)",
		"git status -s":           "Bash(git status:*)",
		"git push --force":        "Bash(git push --force)",
		"git reset --hard HEAD~1": "Bash(git reset --hard HEAD~1)",
		"git push":                "Bash(git push)",
		"ls":                      "Bash(ls)",
		"npm run build":           "Bash(npm run build:*)",
		"git -C x status":         "Bash(git -C x status)",
		"git branch prueba174":    "Bash(git branch prueba174)",
		"git stash list":          "Bash(git stash list)",
		"git diff --output=f":     "Bash(git diff --output=f)",
		"gh pr view 1":            "Bash(gh pr view 1)",
		"go run ./cmd":            "Bash(go run ./cmd)",
		"/bin/sh x.sh":            "Bash(/bin/sh x.sh)",
	} {
		if got := rule(cmd); got != want {
			t.Errorf("%q -> %q, want %q", cmd, got, want)
		}
	}
	s, p, _ := fixture(t)
	p.decode(s, request(t, "b1", "Bash", `{"command":"git status"}`))
	got := (<-s.events).Approval
	if got.Rule != "Bash(git status:*)" || got.AlwaysPersists {
		t.Fatalf("card = %+v", got)
	}
	if err := p.handle(s, action{requestID: "b1", decision: drivers.AllowAlways}); err == nil {
		t.Fatal("always must be refused when local settings are not loaded")
	}
	s.hooks = true
	p.decode(s, request(t, "b2", "Bash", `{"command":"git status"}`))
	if got := (<-s.events).Approval; !got.AlwaysPersists {
		t.Fatalf("card = %+v", got)
	}
}

func quote(s string) string { b, _ := json.Marshal(s); return string(b) }
func jsonOf(v any) string   { b, _ := json.Marshal(v); return string(b) }
