package codex

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestGoalLifecycleUsesUserAuthorizedNativeCalls(t *testing.T) {
	c := savedConversationFixture(t)
	c.savedID = c.thread
	c.goalState.Availability = "available"
	budget := int64(200)
	goal := map[string]any{
		"threadId": c.thread, "objective": "Check test fixture", "status": "active",
		"tokenBudget": budget, "tokensUsed": 30, "timeUsedSeconds": 4,
	}
	done := make(chan error, 1)
	go func() {
		_, err := c.ChangeGoal(t.Context(), drivers.ThreadGoalChange{Action: "save", Objective: "Check test fixture", TokenBudget: &budget})
		done <- err
	}()
	replySavedRPC(t, c, "thread/goal/set", map[string]any{
		"threadId": c.thread, "origin": "user", "objective": "Check test fixture", "status": "active", "tokenBudget": budget,
	}, map[string]any{"goal": goal})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if state := c.GoalState(); state.Goal == nil || state.Goal.Status != "active" || state.Goal.TokensUsed != 30 {
		t.Fatalf("unexpected objective: %+v", state.Goal)
	}
	if err := c.SetPermissionMode(t.Context(), "workspace-write"); !errors.Is(err, drivers.ErrPending) {
		t.Fatalf("permissions changed under the autonomous turn: %v", err)
	}
	receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"t","turn":{"id":"native-goal-turn"}}}`)
	if c.turn == nil || c.turn.id != "native-goal-turn" || (<-c.events).Type != "turn.started" {
		t.Fatal("unsolicited same-thread goal turn was not adopted")
	}
	receiveJSON(t, c, `{"method":"thread/goal/updated","params":{"threadId":"other","goal":{"threadId":"other","objective":"Foreign","status":"paused"}}}`)
	if got := c.GoalState().Goal.Status; got != "active" {
		t.Fatalf("foreign goal changed state: %s", got)
	}
	receiveJSON(t, c, `{"method":"thread/goal/updated","params":{"threadId":"t","goal":{"threadId":"t","objective":"Check test fixture","status":"budgetLimited","tokenBudget":200,"tokensUsed":210,"timeUsedSeconds":5}}}`)
	if got := c.GoalState().Goal; got.Status != "budgetLimited" || got.TokensUsed != 210 {
		t.Fatalf("budget limit was not relayed: %+v", got)
	}
	receiveJSON(t, c, `{"method":"turn/completed","params":{"threadId":"t","turn":{"id":"native-goal-turn","status":"completed"}}}`)
	<-c.events
	for _, test := range []struct{ action, status string }{{"pause", "paused"}, {"resume", "active"}} {
		go func() {
			_, err := c.ChangeGoal(t.Context(), drivers.ThreadGoalChange{Action: test.action})
			done <- err
		}()
		goal["status"] = test.status
		replySavedRPC(t, c, "thread/goal/set", map[string]any{"origin": "user", "status": test.status, "threadId": c.thread}, map[string]any{"goal": goal})
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	go func() {
		_, err := c.ChangeGoal(t.Context(), drivers.ThreadGoalChange{Action: "clear"})
		done <- err
	}()
	replySavedRPC(t, c, "thread/goal/clear", map[string]any{"origin": "user", "threadId": c.thread}, map[string]bool{"cleared": true})
	if err := <-done; err != nil || c.GoalState().Goal != nil {
		t.Fatalf("goal was not cleared: %v", err)
	}
}

func TestSavedGoalInitialReadAndUnsupportedVersion(t *testing.T) {
	c := savedConversationFixture(t)
	if state, err := c.ChangeGoal(t.Context(), drivers.ThreadGoalChange{Action: "save", Objective: "private"}); state.Availability != "ephemeral" || !errors.Is(err, drivers.ErrUnsupported) || len(c.send) != 0 {
		t.Fatalf("ephemeral goal changed: %+v %v", state, err)
	}
	c.savedID = c.thread
	ready := make(chan struct{})
	go func() { c.loadGoal(); close(ready) }()
	request := nextWireMessage(t, c)
	if request.Method != "thread/goal/get" {
		t.Fatalf("unexpected request: %s", request.Method)
	}
	c.receive(rpcMessage{ID: request.ID, Error: json.RawMessage(`{"code":-32600,"message":"goals feature is disabled"}`)})
	<-ready
	if state := c.GoalState(); state.Availability != "unsupported" || state.Goal != nil {
		t.Fatalf("disabled capability was exposed: %+v", state)
	}
}

func TestNewPermissionModeMustBeAppliedBeforeActivatingGoal(t *testing.T) {
	c := savedConversationFixture(t)
	c.savedID = c.thread
	c.goalState.Availability = "available"
	c.appliedGoalMode = "danger-full-access"
	c.mode = "read-only"
	if _, err := c.ChangeGoal(t.Context(), drivers.ThreadGoalChange{Action: "save", Objective: "Synthetic"}); !errors.Is(err, drivers.ErrGoalPolicyPending) || len(c.send) != 0 {
		t.Fatalf("goal accepted mismatched native permissions: %v", err)
	}
}

func TestGoalReadFailureStillTracksAutonomousTurn(t *testing.T) {
	c := savedConversationFixture(t)
	c.savedID = c.thread
	ready := make(chan struct{})
	go func() { c.loadGoal(); close(ready) }()
	request := nextWireMessage(t, c)
	c.receive(rpcMessage{ID: request.ID, Error: json.RawMessage(`{"code":-32603,"message":"read failed"}`)})
	<-ready
	if got := c.GoalState().Availability; got != "error" {
		t.Fatalf("availability = %s", got)
	}
	receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"t","turn":{"id":"autonomous"}}}`)
	select {
	case event := <-c.events:
		if event.Type != "turn.started" || c.ActiveTurnID() != "autonomous" {
			t.Fatalf("autonomous turn was not announced: %+v", event)
		}
	default:
		t.Fatal("missing autonomous turn after a failed goal read")
	}
	receiveJSON(t, c, `{"method":"thread/goal/updated","params":{"threadId":"t","goal":{"threadId":"t","objective":"Fixture","status":"active"}}}`)
	if _, err := c.ChangeGoal(t.Context(), drivers.ThreadGoalChange{Action: "clear"}); !errors.Is(err, drivers.ErrPending) || len(c.send) != 0 {
		t.Fatalf("clearing a busy goal should not reach the App Server: %v", err)
	}
}
