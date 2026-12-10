package session

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestSimultaneousApprovalsWaitInLine(t *testing.T) {
	_, c, f := newApprovalFixture(t, time.Minute, true)
	f.events <- makeRequest("1")
	f.events <- makeRequest("2")
	waitForApproval(t, c, "1")
	if err := c.decide(context.Background(), "2", drivers.Deny); !errors.Is(err, drivers.ErrRequestGone) {
		t.Fatalf("a waiting request is not decidable yet: %v", err)
	}
	if err := c.decide(context.Background(), "1", drivers.Deny); err != nil {
		t.Fatal(err)
	}
	fixtureDecision(t, f, drivers.Deny)
	waitForApproval(t, c, "2")
	if err := c.decide(context.Background(), "2", drivers.Deny); err != nil {
		t.Fatal(err)
	}
	fixtureDecision(t, f, drivers.Deny)
}

func TestRememberingIsRefusedForFileChangesAndWithoutCapability(t *testing.T) {
	_, c, f := newApprovalFixture(t, time.Minute, true)
	f.events <- makeRequest("1")
	waitForApproval(t, c, "1")
	if err := c.decide(context.Background(), "1", drivers.AllowAlways); !errors.Is(err, drivers.ErrInvalid) {
		t.Fatalf("no capability: %v", err)
	}
	c.capabilities.RememberPermissions = true
	if err := c.decide(context.Background(), "1", drivers.AllowAlways); !errors.Is(err, drivers.ErrInvalid) {
		t.Fatalf("file change remembered: %v", err)
	}
	waitForApproval(t, c, "1") // still pending
}

func TestApprovalsWaitFiveMinutesInTheSession(t *testing.T) {
	if approvalLifetime != 5*time.Minute {
		t.Fatal(approvalLifetime)
	}
}

func toolRequest(id, rule string, persists bool) drivers.Event {
	return drivers.Event{Type: "approval.requested", Approval: &drivers.Approval{
		ID: id, Kind: drivers.KindTool, Tool: "Bash", Input: `{"command":"git add -A\ngit commit -m x"}`,
		Rule: rule, AlwaysPersists: persists,
	}}
}

func TestRememberingWithoutARuleKeepsTheRequestDecidable(t *testing.T) {
	_, c, f := newApprovalFixture(t, time.Minute, true)
	c.capabilities.RememberPermissions = true
	f.events <- toolRequest("1", "", false)
	waitForApproval(t, c, "1")
	for _, d := range []drivers.Decision{drivers.AllowSession, drivers.AllowAlways} {
		if err := c.decide(context.Background(), "1", d); !errors.Is(err, drivers.ErrInvalid) {
			t.Fatalf("%s without a rule: %v", d, err)
		}
		waitForApproval(t, c, "1") // still on screen
	}
	if err := c.decide(context.Background(), "1", drivers.Allow); err != nil {
		t.Fatalf("plain allow after a refused remember: %v", err)
	}
	fixtureDecision(t, f, drivers.Allow)
}

func TestAllowAlwaysNeedsARuleThatPersists(t *testing.T) {
	_, c, f := newApprovalFixture(t, time.Minute, true)
	c.capabilities.RememberPermissions = true
	f.events <- toolRequest("1", "Bash(git status:*)", false)
	waitForApproval(t, c, "1")
	if err := c.decide(context.Background(), "1", drivers.AllowAlways); !errors.Is(err, drivers.ErrInvalid) {
		t.Fatalf("always without local settings: %v", err)
	}
	waitForApproval(t, c, "1")
	if err := c.decide(context.Background(), "1", drivers.AllowSession); err != nil {
		t.Fatalf("session rule: %v", err)
	}
	fixtureDecision(t, f, drivers.AllowSession)
}
