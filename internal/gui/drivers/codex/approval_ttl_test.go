package codex

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// The person gets the whole time limit the panel shows, and the driver reports the
// moment it will deny the request so both count down to the same instant.
func TestApprovalWaitsForTheTimeThePanelShows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, n := changeConversation(t, testChange("new.txt", "add", "hola\n"))
		c.handleRequest(fileChangeRequest("1"), n)
		expectTimeLimit(t, c, 5*time.Minute)
		expectDecline(t, c)
	})
}

func TestQuestionWaitsForTheTimeThePanelShows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := parityFixture()
		defer c.stop()
		ask(c, `{"questions":[{"id":"q1","question":"¿Cuál?","options":[{"label":"SQLite"}]}]}`)
		expectTimeLimit(t, c, 5*time.Minute*drivers.QuestionTTLFactor)
	})
}

// An approval late in the time limit is still delivered to Codex.
func TestApprovalAfterAMinuteIsAccepted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, n := changeConversation(t, testChange("new.txt", "add", "hola\n"))
		c.handleRequest(fileChangeRequest("1"), n)
		id := (<-c.events).Approval.ID
		time.Sleep(4 * time.Minute)
		if err := c.Decide(c.ctx, id, drivers.Allow); err != nil {
			t.Fatalf("approval after four minutes: %v", err)
		}
	})
}

func expectTimeLimit(t *testing.T, c *conversation, limit time.Duration) {
	t.Helper()
	approval := (<-c.events).Approval
	if approval == nil {
		t.Fatal("the request did not reach the person")
	}
	if want := time.Now().Add(limit); !approval.Deadline.Equal(want) {
		t.Errorf("deadline = %v, want %v", approval.Deadline, want)
	}
	time.Sleep(limit - time.Second)
	synctest.Wait()
	if len(c.events) != 0 {
		t.Fatalf("denied before the time limit: %+v", <-c.events)
	}
	time.Sleep(time.Second)
	synctest.Wait()
	select {
	case event := <-c.events:
		if event.Type != "approval.resolved" || event.RequestID != approval.ID || event.Reason != "expired" {
			t.Fatalf("event = %+v", event)
		}
	default:
		t.Fatal("the request did not expire")
	}
}
