package codex

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func receiveJSON(t *testing.T, c *conversation, value string) {
	t.Helper()
	var message rpcMessage
	if err := json.Unmarshal([]byte(value), &message); err != nil {
		t.Fatal(err)
	}
	c.receive(message)
}

func nextWireMessage(t *testing.T, c *conversation) rpcMessage {
	t.Helper()
	select {
	case value := <-c.send:
		bytes, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		var msg rpcMessage
		if err := json.Unmarshal(bytes, &msg); err != nil {
			t.Fatal(err)
		}
		return msg
	case <-time.After(time.Second):
		t.Fatal("no message on the App Server wire")
		return rpcMessage{}
	}
}

func TestInterruptKeepsTheThreadAndIgnoresTheOldTurn(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	c.waiting = make(map[int64]chan rpcMessage)
	ask(c, `{"questions":[{"id":"q","question":"Which one?"}]}`)
	question := (<-c.events).Approval

	interrupted := make(chan error, 1)
	go func() { interrupted <- c.Interrupt(t.Context()) }()
	if denied := nextWireMessage(t, c); string(denied.ID) != "7" || string(denied.Result) != `{"answers":{}}` {
		t.Fatalf("unresolved question: %+v", denied)
	}
	request := nextWireMessage(t, c)
	if request.Method != "turn/interrupt" || string(request.Params) != `{"threadId":"t","turnId":"u"}` {
		t.Fatalf("unexpected interrupt RPC: %+v", request)
	}
	if err := c.Answer(t.Context(), question.ID, map[string]string{"Which one?": "one"}); !errors.Is(err, drivers.ErrRequestGone) {
		t.Fatalf("interrupted question still answers: %v", err)
	}
	if event := <-c.events; event.Type != "approval.resolved" || event.RequestID != question.ID || event.Decision != drivers.Deny {
		t.Fatalf("wrong resolution: %+v", event)
	}
	c.receive(rpcMessage{ID: request.ID, Result: json.RawMessage(`{}`)})
	if len(c.events) != 0 {
		t.Fatal("acknowledgement must not finish the turn")
	}
	receiveJSON(t, c, `{"method":"turn/completed","params":{"threadId":"t","turn":{"id":"u","status":"interrupted"}}}`)
	if err := <-interrupted; err != nil {
		t.Fatal(err)
	}
	if event := <-c.events; event.Type != "turn.cancelled" {
		t.Fatalf("wrong terminal event: %+v", event)
	}
	if err := c.Interrupt(t.Context()); err != nil || len(c.send) != 0 || len(c.events) != 0 {
		t.Fatalf("interrupt while idle must be a no-op: %v", err)
	}

	sent := make(chan error, 1)
	go func() { sent <- c.Send(t.Context(), drivers.Message{Text: "follow-up"}) }()
	request = nextWireMessage(t, c)
	var params struct{ ThreadID string }
	if request.Method != "turn/start" || json.Unmarshal(request.Params, &params) != nil || params.ThreadID != "t" {
		t.Fatalf("follow-up did not use the original thread: %+v", request)
	}
	<-c.events // user.message
	<-c.events // turn.started
	// An interrupt while turn/start is in flight must wait for this turn's ID.
	go func() { interrupted <- c.Interrupt(t.Context()) }()
	receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"t","turn":{"id":"v"}}}`)
	c.receive(rpcMessage{ID: request.ID, Result: json.RawMessage(`{"turn":{"id":"v"}}`)})
	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	request = nextWireMessage(t, c)
	if request.Method != "turn/interrupt" || string(request.Params) != `{"threadId":"t","turnId":"v"}` {
		t.Fatalf("interrupt targeted the wrong turn: %+v", request)
	}
	receiveJSON(t, c, `{"method":"turn/completed","params":{"threadId":"t","turn":{"id":"u","status":"interrupted"}}}`)
	if len(c.events) != 0 || !errors.Is(c.Send(t.Context(), drivers.Message{Text: "third"}), drivers.ErrPending) {
		t.Fatal("late completion freed the current turn")
	}
	// The terminal event can also precede the RPC acknowledgement.
	receiveJSON(t, c, `{"method":"turn/completed","params":{"threadId":"t","turn":{"id":"v","status":"interrupted"}}}`)
	c.receive(rpcMessage{ID: request.ID, Result: json.RawMessage(`{}`)})
	if err := <-interrupted; err != nil {
		t.Fatal(err)
	}
	if event := <-c.events; event.Type != "turn.cancelled" {
		t.Fatalf("wrong terminal event: %+v", event)
	}
}

func TestInterruptWithCanceledContextLeavesTurnAvailable(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := c.Interrupt(ctx); !errors.Is(err, context.Canceled) || len(c.events) != 0 || len(c.send) != 0 {
		t.Fatalf("canceled request touched the session: %v", err)
	}
}

func TestInterruptInvalidatesPendingFileApproval(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	c.dir = t.TempDir()
	c.waiting = make(map[int64]chan rpcMessage)
	c.changes = make(map[itemKey]fileChange)
	c.seen = make(map[itemKey]bool)
	key := itemKey{"t", "u", "file-item"}
	c.changes[key] = testChange("review.txt", "add", "exact\n")
	receiveJSON(t, c, `{"id":10,"method":"item/fileChange/requestApproval","params":{"threadId":"t","turnId":"u","itemId":"file-item"}}`)
	approval := (<-c.events).Approval
	if approval == nil || approval.After != "exact\n" {
		t.Fatalf("expected a reviewed diff, got %+v", approval)
	}
	interrupted := make(chan error, 1)
	go func() { interrupted <- c.Interrupt(t.Context()) }()
	denied := nextWireMessage(t, c)
	if string(denied.ID) != "10" || string(denied.Result) != `{"decision":"decline"}` {
		t.Fatalf("pending diff was not declined: %+v", denied)
	}
	request := nextWireMessage(t, c)
	if request.Method != "turn/interrupt" {
		t.Fatalf("unexpected interrupt RPC: %+v", request)
	}
	if err := c.Decide(t.Context(), approval.ID, drivers.Allow); !errors.Is(err, drivers.ErrRequestGone) {
		t.Fatalf("interrupted diff still accepts approval: %v", err)
	}
	if event := <-c.events; event.Type != "approval.resolved" || event.RequestID != approval.ID {
		t.Fatalf("wrong resolution: %+v", event)
	}
	c.receive(rpcMessage{ID: request.ID, Result: json.RawMessage(`{}`)})
	receiveJSON(t, c, `{"method":"turn/completed","params":{"threadId":"t","turn":{"id":"u","status":"interrupted"}}}`)
	if err := <-interrupted; err != nil {
		t.Fatal(err)
	}
	<-c.events // turn.cancelled
	if _, err := os.Stat(filepath.Join(c.dir, "review.txt")); !os.IsNotExist(err) {
		t.Fatalf("interrupted change reached disk: %v", err)
	}

	sent := make(chan error, 1)
	go func() { sent <- c.Send(t.Context(), drivers.Message{Text: "follow-up"}) }()
	request = nextWireMessage(t, c)
	receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"t","turn":{"id":"v"}}}`)
	c.receive(rpcMessage{ID: request.ID, Result: json.RawMessage(`{"turn":{"id":"v"}}`)})
	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	<-c.events // user.message
	<-c.events // turn.started
	key.turn = "v"
	c.changes[key] = testChange("review.txt", "add", "revised\n")
	receiveJSON(t, c, `{"id":11,"method":"item/fileChange/requestApproval","params":{"threadId":"t","turnId":"v","itemId":"file-item"}}`)
	event := <-c.events
	if event.Type != "approval.requested" || event.Approval == nil || event.Approval.ID == approval.ID || event.Approval.After != "revised\n" {
		t.Fatalf("expected to review a fresh diff: %+v", event)
	}
	defer c.clearPermission()
}
