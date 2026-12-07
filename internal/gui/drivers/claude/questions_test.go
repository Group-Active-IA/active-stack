package claude

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func request(t *testing.T, id, tool, input string) wireEvent {
	t.Helper()
	var e wireEvent
	e.Type, e.RequestID = "control_request", id
	e.Request.Subtype, e.Request.Tool = "can_use_tool", tool
	e.Request.Input = json.RawMessage(input)
	return e
}

const askInput = `{"questions":[{"question":"¿Qué color preferís?","header":"Color","multiSelect":false,"options":[{"label":"Rojo","description":"r"},{"label":"Azul","description":"a"}]}]}`

func TestAQuestionBecomesAnApprovalOfKindQuestionWithALongerLimit(t *testing.T) {
	s, p, _ := fixture(t)
	if !p.decode(s, request(t, "q1", "AskUserQuestion", askInput)) {
		t.Fatal("decode stopped")
	}
	got := (<-s.events).Approval
	if got == nil || got.Kind != drivers.KindQuestion || len(got.Questions) != 1 || got.Questions[0].Options[1].Label != "Azul" {
		t.Fatalf("approval = %+v", got)
	}
	if left := time.Until(p.pending.expires); left < s.approvalTTL*2 {
		t.Fatalf("a question must wait longer than a diff: %v", left)
	}
}

func TestAnswersGoBackMergedIntoTheOriginalInput(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, request(t, "q1", "AskUserQuestion", askInput))
	<-s.events
	if err := p.handle(s, action{requestID: "q1", decision: drivers.Allow, answers: map[string]string{"¿Qué color preferís?": "Azul"}}); err != nil {
		t.Fatal(err)
	}
	sent := <-s.write
	var reply struct {
		Response struct {
			Response struct {
				Behavior     string `json:"behavior"`
				UpdatedInput struct {
					Answers map[string]string `json:"answers"`
				} `json:"updatedInput"`
			} `json:"response"`
		} `json:"response"`
	}
	data, _ := json.Marshal(sent)
	if err := json.Unmarshal(data, &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Response.Response.Behavior != "allow" || reply.Response.Response.UpdatedInput.Answers["¿Qué color preferís?"] != "Azul" {
		t.Fatalf("reply = %s", data)
	}
}

func TestAnswersMustMatchTheQuestionsAsked(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, request(t, "q1", "AskUserQuestion", askInput))
	<-s.events
	for _, answers := range []map[string]string{{}, {"otra pregunta": "x"}, {"¿Qué color preferís?": "  "}} {
		if err := p.handle(s, action{requestID: "q1", decision: drivers.Allow, answers: answers}); err == nil {
			t.Fatalf("answers %v must be refused", answers)
		}
	}
	if err := p.handle(s, action{requestID: "q1", decision: drivers.Allow}); err == nil {
		t.Fatal("a question cannot be approved without answers")
	}
	if p.pending == nil {
		t.Fatal("a refused answer must leave the question pending")
	}
}

func TestMCPToolsAreShownWithTheirParametersAndOtherToolsStayRefused(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, request(t, "m1", "mcp__calendar__create_event", `{"title":  "Reunión", "when":"mañana"}`))
	got := (<-s.events).Approval
	if got == nil || got.Kind != drivers.KindTool || got.Tool != "mcp__calendar__create_event" || got.Input != `{"title":"Reunión","when":"mañana"}` {
		t.Fatalf("approval = %+v", got)
	}
	if err := p.handle(s, action{requestID: "m1", decision: drivers.Allow}); err != nil {
		t.Fatal(err)
	}
	expectDecision(t, s, drivers.Allow)
	p.decode(s, request(t, "b1", "WebFetch", `{"url":"https://example.com"}`))
	expectDecision(t, s, drivers.Deny)
}

func TestBashAndSubagentsAreShownBeforeTheyRun(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, request(t, "b1", "Bash", `{"command":"npm test","description":"Corre las pruebas"}`))
	got := (<-s.events).Approval
	if got == nil || got.Kind != drivers.KindTool || got.Tool != "Bash" || !strings.Contains(got.Input, `"command":"npm test"`) {
		t.Fatalf("approval = %+v", got)
	}
}
