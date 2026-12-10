package codex

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func parityFixture() *conversation {
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan struct{})
	close(ready)
	turn := newTurn()
	turn.identify("u")
	return &conversation{
		ctx: ctx, stop: cancel, events: make(chan drivers.Event, 16), send: make(chan any, 16),
		thread: "t", turn: turn, skillsReady: ready,
		skills: map[string]string{"sdd-apply": "/skills/sdd-apply/SKILL.md"},
	}
}

func TestSkillsAndCommandsAreRecognised(t *testing.T) {
	c := parityFixture()
	for _, text := range []string{"/sdd-apply ahora", "$sdd-apply ahora"} {
		got, err := c.parseCall(context.Background(), text)
		if err != nil || len(got.skills) != 1 || got.skills[0].path == "" || got.text != "$sdd-apply ahora" {
			t.Fatalf("%q = %+v, %v", text, got, err)
		}
	}
	if got, err := c.parseCall(context.Background(), "/compact"); err != nil || !got.compact {
		t.Fatalf("compact = %+v, %v", got, err)
	}
	if got, err := c.parseCall(context.Background(), "cuánto vale $HOME"); err != nil || len(got.skills) != 0 {
		t.Fatalf("plain text = %+v, %v", got, err)
	}
	if _, err := c.parseCall(context.Background(), "/inventado"); err == nil {
		t.Fatal("an unknown command was accepted")
	}
}

func TestStartedItemsAreReportedAsTools(t *testing.T) {
	c := parityFixture()
	var n notification
	raw := `{"threadId":"t","turnId":"u","item":{"id":"1","type":"mcpToolCall","server":"docs","tool":"search"}}`
	if err := json.Unmarshal([]byte(raw), &n); err != nil {
		t.Fatal(err)
	}
	c.handleNotification("item/started", n)
	if event := <-c.events; event.Type != "tool.used" || event.Text != "docs.search" {
		t.Fatalf("event = %+v", event)
	}
}

func ask(c *conversation, params string) {
	c.handleRequest(rpcMessage{ID: json.RawMessage(`7`), Method: "item/tool/requestUserInput", Params: json.RawMessage(params)},
		notification{ThreadID: "t", TurnID: "u"})
}

func TestQuestionsReachThePersonAndAnswersGoBack(t *testing.T) {
	c := parityFixture()
	ask(c, `{"questions":[{"id":"q1","header":"Base","question":"¿Cuál?","options":[{"label":"SQLite","description":"local"}]}]}`)
	event := <-c.events
	if event.Approval == nil || event.Approval.Kind != drivers.KindQuestion || event.Approval.Questions[0].Options[0].Label != "SQLite" {
		t.Fatalf("event = %+v", event)
	}
	if err := c.Answer(context.Background(), event.Approval.ID, map[string]string{"¿Cuál?": "SQLite"}); err != nil {
		t.Fatal(err)
	}
	sent, _ := json.Marshal(<-c.send)
	if string(sent) != `{"id":7,"result":{"answers":{"q1":{"answers":["SQLite"]}}}}` {
		t.Fatalf("sent = %s", sent)
	}
}

func TestSecretQuestionsAreRefused(t *testing.T) {
	c := parityFixture()
	ask(c, `{"questions":[{"id":"k","header":"Clave","question":"Token","isSecret":true}]}`)
	if len(c.events) != 0 || c.question != nil {
		t.Fatal("the person was asked for a secret")
	}
	<-c.send
}

func TestQuestionsFromAnEarlierTurnAreRefused(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	receiveJSON(t, c, `{"id":7,"method":"item/tool/requestUserInput","params":{"threadId":"t","turnId":"earlier","questions":[{"id":"q","question":"Which one?"}]}}`)
	reply := nextWireMessage(t, c)
	if string(reply.ID) != "7" || len(reply.Error) == 0 || len(c.events) != 0 || c.question != nil {
		t.Fatalf("stale question reached the current turn: response=%+v", reply)
	}
}

func TestToolUsedHidesFreeText(t *testing.T) {
	cases := []struct {
		item, tool, target string
	}{
		{`{"type":"commandExecution","command":"/usr/bin/curl -H \"Authorization: Bearer sk-secreto\" https://x"}`, "Bash", ""},
		{`{"type":"commandExecution","command":"\"C:\\Program Files\\nodejs\\npm.cmd\" test"}`, "Bash", ""},
		{`{"type":"commandExecution","command":"TOKEN=sk-secreto npm test"}`, "Bash", ""},
		{`{"type":"commandExecution","command":"TOKEN=first\\ part npm test"}`, "Bash", ""},
		{`{"type":"commandExecution","command":"API_KEY=abc123 /usr/bin/curl https://x"}`, "Bash", ""},
		{`{"type":"commandExecution","command":"env A=1 B=\"dos palabras\" node app.js"}`, "Bash", ""},
		{`{"type":"commandExecution","command":"TOKEN=sk-secreto"}`, "Bash", ""},
		{`{"type":"commandExecution","command":"./run=sk-secreto"}`, "Bash", ""},
		{`{"type":"collabAgentToolCall","prompt":"usa el token sk-secreto"}`, "Task", ""},
		{`{"type":"webSearch","query":"sk-secreto"}`, "WebSearch", ""},
		{`{"type":"imageView","path":"docs/plano.png"}`, "Read", "docs/plano.png"},
	}
	for _, c := range cases {
		var n notification
		if err := json.Unmarshal([]byte(`{"item":`+c.item+`}`), &n); err != nil {
			t.Fatal(err)
		}
		tool, target, ok := toolUsed(n)
		if !ok || tool != c.tool || target != c.target {
			t.Errorf("%s: %q %q %v", c.item, tool, target, ok)
		}
	}
}
