package claude

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func written(t *testing.T, s *conversation) string {
	t.Helper()
	select {
	case v := <-s.write:
		data, _ := json.Marshal(v)
		return string(data)
	default:
		t.Fatal("nothing written")
		return ""
	}
}

func TestInterruptAsksTheCLIAndKeepsTheSession(t *testing.T) {
	s, p, _ := fixture(t)
	if err := p.handle(s, action{interrupt: true}); err != nil {
		t.Fatal(err)
	}
	if got := written(t, s); !strings.Contains(got, `"subtype":"interrupt"`) {
		t.Fatalf("written = %s", got)
	}
	if s.ctx.Err() != nil {
		t.Fatal("interrupt must not end the session")
	}
	// The result of the interrupted turn ends it as cancelled and the session lives on.
	if !p.decode(s, wireEvent{Type: "result", Subtype: "error_during_execution", IsError: true}) {
		t.Fatal("result of an interrupted turn stopped the session")
	}
	if ev := <-s.events; ev.Type != "turn.cancelled" {
		t.Fatalf("event = %+v", ev)
	}
	if p.turn || !p.interruptAt.IsZero() {
		t.Fatal("turn state not cleared")
	}
}

func TestInterruptDeniesPendingApprovalsFirst(t *testing.T) {
	s, p, file := fixture(t)
	p.decode(s, editRequest(t, "a", file))
	p.decode(s, editRequest(t, "b", file))
	<-s.events
	<-s.events
	if err := p.handle(s, action{interrupt: true}); err != nil {
		t.Fatal(err)
	}
	if p.pending != nil || len(p.waiting) != 0 {
		t.Fatal("approvals not cleared")
	}
	if !strings.Contains(written(t, s), `"behavior":"deny"`) || !strings.Contains(written(t, s), `"behavior":"deny"`) ||
		!strings.Contains(written(t, s), "interrupt") {
		t.Fatal("expected two denials then the interrupt")
	}
}

func TestInterruptStopsTheProcessWhenTheCLIDoesNotAnswer(t *testing.T) {
	s, p, _ := fixture(t)
	_ = p.handle(s, action{interrupt: true})
	p.interruptAt = time.Now().Add(-time.Second)
	p.expire(s)
	if s.ctx.Err() == nil {
		t.Fatal("process kept running past the grace period")
	}
}

func TestInterruptWithoutATurnDoesNothing(t *testing.T) {
	s, p, _ := fixture(t)
	p.turn = false
	if err := p.handle(s, action{interrupt: true}); err != nil || len(s.write) != 0 {
		t.Fatalf("err=%v writes=%d", err, len(s.write))
	}
}

func TestSimultaneousApprovalsQueueInsteadOfBeingRefused(t *testing.T) {
	s, p, file := fixture(t)
	p.decode(s, editRequest(t, "one", file))
	p.decode(s, editRequest(t, "two", file))
	if len(s.write) != 0 {
		t.Fatal("the second request was answered instead of queued")
	}
	if first, second := <-s.events, <-s.events; first.Approval.ID != "one" || second.Approval.ID != "two" {
		t.Fatalf("events %+v %+v", first, second)
	}
	if err := p.handle(s, action{requestID: "two", decision: drivers.Allow}); err != nil {
		t.Fatal(err)
	}
	expectDecision(t, s, drivers.Allow)
	if p.pending == nil || p.pending.id != "one" {
		t.Fatal("the first request must stay current")
	}
	if err := p.handle(s, action{requestID: "one", decision: drivers.Deny}); err != nil {
		t.Fatal(err)
	}
	if p.pending != nil {
		t.Fatal("queue not empty")
	}
}

func TestApprovalsWaitFiveMinutes(t *testing.T) {
	if approvalTTL != 5*time.Minute {
		t.Fatalf("ttl = %v", approvalTTL)
	}
}

func TestAllowAlwaysSendsARuleOnlyForToolCalls(t *testing.T) {
	s, p, file := fixture(t)
	s.hooks = true
	p.decode(s, request(t, "b1", "Bash", `{"command":"git status"}`))
	<-s.events
	if err := p.handle(s, action{requestID: "b1", decision: drivers.AllowSession}); err != nil {
		t.Fatal(err)
	}
	got := written(t, s)
	for _, want := range []string{`"behavior":"allow"`, `"updatedPermissions"`, `"destination":"session"`, `"ruleContent":"git status:*"`, `"toolName":"Bash"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	p.decode(s, request(t, "b2", "Bash", `{"command":"sudo rm -rf x"}`))
	<-s.events
	_ = p.handle(s, action{requestID: "b2", decision: drivers.AllowAlways})
	got = written(t, s)
	if !strings.Contains(got, `"destination":"localSettings"`) || !strings.Contains(got, `"ruleContent":"sudo rm -rf x"`) {
		t.Fatalf("risky command must match exactly: %s", got)
	}
	// A file change is never remembered.
	p.decode(s, editRequest(t, "e1", file))
	<-s.events
	if err := p.handle(s, action{requestID: "e1", decision: drivers.AllowAlways}); !errors.Is(err, drivers.ErrInvalid) {
		t.Fatalf("file change remembered: %v", err)
	}
	if p.find("e1") == nil {
		t.Fatal("the refused decision must leave the request pending")
	}
}
