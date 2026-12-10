package codex

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestSteerSendsToTheObservedTurn(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	c.waiting = make(map[int64]chan rpcMessage)
	if c.ActiveTurnID() != "u" {
		t.Fatal("the active turn was not reported")
	}
	if err := c.Steer(t.Context(), "prior", drivers.Message{Text: "older"}); !errors.Is(err, drivers.ErrTurnChanged) {
		t.Fatalf("stale turn accepted: %v", err)
	}
	if len(c.send) != 0 {
		t.Fatal("the stale input reached the wire")
	}
	result := make(chan error, 1)
	go func() { result <- c.Steer(t.Context(), "u", drivers.Message{Text: "focus here"}) }()
	msg := nextWireMessage(t, c)
	var params struct {
		ThreadID, ExpectedTurnID string
		Input                    []struct{ Type, Text string }
	}
	if msg.Method != "turn/steer" || json.Unmarshal(msg.Params, &params) != nil ||
		params.ThreadID != "t" || params.ExpectedTurnID != "u" || len(params.Input) != 1 ||
		params.Input[0].Type != "text" || params.Input[0].Text != "focus here" {
		t.Fatalf("unexpected request: %+v", msg)
	}
	c.receive(rpcMessage{ID: msg.ID, Result: json.RawMessage(`{"turnId":"u"}`)})
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	event := <-c.events
	if event.Type != "user.message" || event.Text != "focus here" || event.Reason != "steerAccepted" || len(c.events) != 0 || c.ActiveTurnID() != "u" {
		t.Fatalf("steering opened a new turn or lost the user message: %+v", event)
	}
}

func TestSteerDoesNotRetryOrPublishRejectedInput(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reply rpcMessage
		want  error
	}{
		{"native rejected stale turn", rpcMessage{Error: json.RawMessage(`{"code":-32600}`)}, drivers.ErrTurnChanged},
		{"native response targeted another turn", rpcMessage{Result: json.RawMessage(`{"turnId":"different"}`)}, drivers.ErrProtocol},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := parityFixture()
			defer c.stop()
			c.waiting = make(map[int64]chan rpcMessage)
			result := make(chan error, 1)
			go func() { result <- c.Steer(t.Context(), "u", drivers.Message{Text: "keep in draft"}) }()
			msg := nextWireMessage(t, c)
			tc.reply.ID = msg.ID
			c.receive(tc.reply)
			if err := <-result; !errors.Is(err, tc.want) {
				t.Fatalf("result: %v", err)
			}
			if len(c.events) != 0 || len(c.send) != 0 || c.ActiveTurnID() != "u" {
				t.Fatal("rejected input changed the active turn, transcript or queue")
			}
		})
	}
}

func TestSteerUnavailableDuringCompaction(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	c.turn.compaction = true
	if c.ActiveTurnID() != "" {
		t.Fatal("compaction advertised a steerable turn")
	}
	if err := c.Steer(t.Context(), "u", drivers.Message{Text: "keep in draft"}); !errors.Is(err, drivers.ErrTurnChanged) || len(c.send) != 0 {
		t.Fatalf("compaction accepted steering: %v", err)
	}
}

func TestSteerKeepsDraftWhenInterruptWinsBeforeAcknowledgement(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	c.waiting = make(map[int64]chan rpcMessage)
	result := make(chan error, 1)
	go func() {
		result <- c.Steer(t.Context(), "u", drivers.Message{Text: "keep in draft"})
	}()
	msg := nextWireMessage(t, c)
	c.mu.Lock()
	c.turn.interrupting = true
	c.mu.Unlock()
	c.receive(rpcMessage{ID: msg.ID, Result: json.RawMessage(`{"turnId":"u"}`)})
	if err := <-result; !errors.Is(err, drivers.ErrTurnChanged) || len(c.events) != 0 {
		t.Fatalf("steering reached the transcript after Stop: %v", err)
	}
}
