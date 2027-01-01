package codex

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestNativePlanningUsesSelectedModelAndReadOnlyThenRestoresPermissions(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	c.turn = nil
	c.waiting = make(map[int64]pendingRPC)
	c.modelName, c.modelSel, c.override = "model-default", "model-selected", "high"
	c.mode = "workspace-write"
	c.planning = &drivers.PlanningState{Available: true, Mode: "default"}

	if err := c.Send(t.Context(), drivers.Message{Text: " /plan "}); err != nil {
		t.Fatal(err)
	}
	if len(c.send) != 0 || len(c.events) != 0 || c.PlanningState().Mode != "plan" {
		t.Fatal("the local mode command started a turn")
	}
	request := func(text, id, mode, sandbox, approval string) {
		t.Helper()
		sent := make(chan error, 1)
		go func() { sent <- c.Send(t.Context(), drivers.Message{Text: text}) }()
		message := nextWireMessage(t, c)
		var p struct {
			ApprovalPolicy    string
			SandboxPolicy     struct{ Type string }
			CollaborationMode struct {
				Mode     string
				Settings struct {
					Model        string
					Reasoning    string          `json:"reasoning_effort"`
					Instructions json.RawMessage `json:"developer_instructions"`
				}
			}
		}
		if message.Method != "turn/start" || json.Unmarshal(message.Params, &p) != nil ||
			p.CollaborationMode.Mode != mode || p.CollaborationMode.Settings.Model != "model-selected" ||
			p.CollaborationMode.Settings.Reasoning != "high" || string(p.CollaborationMode.Settings.Instructions) != "null" ||
			p.SandboxPolicy.Type != sandbox || p.ApprovalPolicy != approval {
			t.Fatalf("unexpected native request: %s", message.Params)
		}
		c.receive(rpcMessage{ID: message.ID, Result: json.RawMessage(`{"turn":{"id":"` + id + `"}}`)})
		if err := <-sent; err != nil {
			t.Fatal(err)
		}
	}

	request("a task to plan", "plan-turn", "plan", "readOnly", "never")
	if _, err := c.SetPlanningMode(t.Context(), "default"); !errors.Is(err, drivers.ErrPending) {
		t.Fatalf("active plan allowed a mode change: %v", err)
	}

	receiveJSON(t, c, `{"method":"turn/plan/updated","params":{"threadId":"t","turnId":"old","plan":[{"step":"old","status":"pending"}]}}`)
	if got := c.PlanningState(); len(got.Steps) != 0 {
		t.Fatalf("an old turn changed the plan: %+v", got)
	}
	receiveJSON(t, c, `{"method":"turn/plan/updated","params":{"threadId":"t","turnId":"plan-turn","plan":[{"step":"Read the docs","status":"completed"},{"step":"Review findings","status":"pending"}]}}`)
	receiveJSON(t, c, `{"method":"item/plan/delta","params":{"threadId":"t","turnId":"plan-turn","itemId":"item","delta":"partial"}}`)
	if got := c.PlanningState(); got.Proposal != "partial" || len(got.Steps) != 2 || got.TurnID != "plan-turn" {
		t.Fatalf("incorrect streaming plan: %+v", got)
	}
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"plan-turn","item":{"id":"item","type":"plan","text":"Final proposal"}}}`)
	receiveJSON(t, c, `{"method":"turn/completed","params":{"threadId":"t","turn":{"id":"plan-turn","status":"completed"}}}`)
	if got := c.PlanningState(); got.Status != "completed" || got.Proposal != "Final proposal" {
		t.Fatalf("incorrect completed plan: %+v", got)
	}
	if state, err := c.SetPlanningMode(t.Context(), "reject"); err != nil || state.Status != "rejected" || state.Mode != "plan" {
		t.Fatalf("reject did not leave the chat in plan mode: %+v, %v", state, err)
	}
	if _, err := c.SetPlanningMode(t.Context(), "default"); err != nil {
		t.Fatal(err)
	}
	request("implement", "implementation-turn", "default", "workspaceWrite", "on-request")
}

func TestPlanRefusesUnexpectedWriteApprovalWhileKeepingQuestions(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	c.turn.planning = true
	c.mode = "danger-full-access"
	receiveJSON(t, c, `{"id":1,"method":"item/fileChange/requestApproval","params":{"threadId":"t","turnId":"u","itemId":"write"}}`)
	if refused := nextWireMessage(t, c); string(refused.Result) != `{"decision":"decline"}` {
		t.Fatalf("unexpected file approval result: %s", refused.Result)
	}
	expectNotice(t, c)
	ask(c, `{"questions":[{"id":"detail","question":"Which deliverable?"}]}`)
	if event := <-c.events; event.Type != "approval.requested" || event.Approval == nil {
		t.Fatalf("question did not reach the operator: %+v", event)
	}
}

func TestPlanCancellationAndUnavailablePreserveRegularChat(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	c.turn.planning = true
	c.turn.interrupting = true
	c.planning = &drivers.PlanningState{Available: true, Mode: "plan"}
	receiveJSON(t, c, `{"method":"turn/completed","params":{"threadId":"t","turn":{"id":"u","status":"interrupted"}}}`)
	if got := c.PlanningState(); got.Status != "cancelled" || got.Mode != "plan" || got.TurnID != "u" {
		t.Fatalf("interruption did not cancel the plan: %+v", got)
	}
	c.planning = &drivers.PlanningState{Mode: "default"}
	if _, err := c.SetPlanningMode(t.Context(), "plan"); !errors.Is(err, drivers.ErrUnsupported) {
		t.Fatalf("unsupported native plan mode returned %v", err)
	}
	regular := newTurn()
	if mode := c.collabParams(regular); mode != nil || regular.planning {
		t.Fatalf("regular chat was affected by a missing native mode: %+v", mode)
	}
}
