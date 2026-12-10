package claude

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func planInput(plan string) string {
	data, _ := json.Marshal(map[string]string{"plan": plan})
	return string(data)
}

func TestExitPlanModeIsShownAsAPlan(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, request(t, "p1", "ExitPlanMode", planInput("## Plan\n1. Hacer algo")))
	got := (<-s.events).Approval
	if got == nil || got.Kind != drivers.KindPlan || got.Tool != "ExitPlanMode" || got.Plan != "## Plan\n1. Hacer algo" || got.PlanTruncated || got.Input != "" {
		t.Fatalf("approval = %+v", got)
	}
}

func TestALongPlanIsCutAndMarked(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, request(t, "p1", "ExitPlanMode", planInput(strings.Repeat("a", 40<<10))))
	got := (<-s.events).Approval
	if got == nil || !got.PlanTruncated || len(got.Plan) != maxPlanText {
		t.Fatalf("approval = %+v", got)
	}
}

func TestAnEmptyOrBrokenPlanIsRefused(t *testing.T) {
	for _, input := range []string{`{}`, planInput("  "), `{"plan":`, `{"plan":5}`} {
		s, p, _ := fixture(t)
		p.decode(s, request(t, "p1", "ExitPlanMode", input))
		expectDecision(t, s, drivers.Deny)
	}
}

func TestApprovingThePlanLeavesPlanModeForTheModeBeforeIt(t *testing.T) {
	s, p, _ := fixture(t)
	s.mode = "manual"
	if !p.decode(s, request(t, "e1", "EnterPlanMode", `{}`)) {
		t.Fatal("decode")
	}
	if got := (<-s.events).Approval; got == nil || got.Kind != drivers.KindTool || got.Tool != "EnterPlanMode" {
		t.Fatalf("approval = %+v", got)
	}
	if err := p.handle(s, action{requestID: "e1", decision: drivers.Allow}); err != nil {
		t.Fatal(err)
	}
	<-s.events // approval.resolved
	if m := <-s.events; m.Type != "permission.mode" || m.Text != "plan" || s.mode != "plan" {
		t.Fatalf("event = %+v mode=%q", m, s.mode)
	}
	if data, _ := json.Marshal(<-s.write); !strings.Contains(string(data), `"type":"setMode"`) || !strings.Contains(string(data), `"mode":"plan"`) {
		t.Fatalf("response = %s", data)
	}
	p.decode(s, request(t, "p1", "ExitPlanMode", planInput("hacer")))
	<-s.events
	if err := p.handle(s, action{requestID: "p1", decision: drivers.Allow}); err != nil {
		t.Fatal(err)
	}
	<-s.events // approval.resolved
	if m := <-s.events; m.Type != "permission.mode" || m.Text != "manual" || s.mode != "manual" {
		t.Fatalf("event = %+v mode=%q", m, s.mode)
	}
	data, _ := json.Marshal(<-s.write)
	if !strings.Contains(string(data), `"type":"setMode"`) || !strings.Contains(string(data), `"mode":"default"`) {
		t.Fatalf("response = %s", data)
	}
}

func TestApprovingAPlanWithoutAPreviousModeAcceptsEdits(t *testing.T) {
	s, p, _ := fixture(t)
	s.mode = "plan"
	p.decode(s, request(t, "p1", "ExitPlanMode", planInput("hacer")))
	<-s.events
	if err := p.handle(s, action{requestID: "p1", decision: drivers.Allow}); err != nil {
		t.Fatal(err)
	}
	if s.mode != "acceptEdits" {
		t.Fatalf("mode = %q", s.mode)
	}
}

func TestRejectingThePlanStaysInPlanMode(t *testing.T) {
	s, p, _ := fixture(t)
	s.mode = "plan"
	p.decode(s, request(t, "p1", "ExitPlanMode", planInput("hacer")))
	<-s.events
	if err := p.handle(s, action{requestID: "p1", decision: drivers.Deny}); err != nil {
		t.Fatal(err)
	}
	expectDecision(t, s, drivers.Deny)
	if s.mode != "plan" || len(s.events) != 1 {
		t.Fatalf("mode=%q events=%d", s.mode, len(s.events))
	}
}

func TestAPlanCannotBeRemembered(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, request(t, "p1", "ExitPlanMode", planInput("hacer")))
	<-s.events
	if err := p.handle(s, action{requestID: "p1", decision: drivers.AllowSession}); err == nil {
		t.Fatal("a plan is approved one by one")
	}
}

func TestPlanToolsAreInTheProfile(t *testing.T) {
	args := arguments(true, "", nil, true)
	for i, a := range args {
		if a == "--tools" && (!strings.Contains(args[i+1], "EnterPlanMode") || !strings.Contains(args[i+1], "ExitPlanMode")) {
			t.Fatalf("tools = %s", args[i+1])
		}
	}
}
