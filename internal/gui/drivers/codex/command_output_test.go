package codex

import (
	"encoding/json"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestNativeCommandResultsBelongToTheCurrentTurn(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	receiveJSON(t, c, `{"method":"item/started","params":{"threadId":"t","turnId":"u","item":{"type":"commandExecution","id":"cmd","command":"printf demo"}}}`)
	start := <-c.events
	if start.Type != "tool.used" || start.ID == "" || start.Detail != "" || start.Text != "Bash" {
		t.Fatalf("wrong tool started event: %+v", start)
	}
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"stale","item":{"type":"commandExecution","id":"cmd","status":"failed","exitCode":2}}}`)
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"other","turnId":"u","item":{"type":"commandExecution","id":"cmd","status":"failed","exitCode":2}}}`)
	if len(c.events) != 0 {
		t.Fatal("accepted an unrelated command result")
	}
	params, err := json.Marshal(map[string]any{"threadId": "t", "turnId": "u", "item": map[string]any{
		"type": "commandExecution", "id": "cmd", "status": "completed", "exitCode": 0, "aggregatedOutput": "OPENAI_API_KEY=synthetic-credential",
	}})
	if err != nil {
		t.Fatal(err)
	}
	c.receive(rpcMessage{Method: "item/completed", Params: params})
	if len(c.events) != 1 {
		t.Fatalf("wrong result count: %d", len(c.events))
	}
	complete := <-c.events
	if complete.Type != "tool.result" || complete.ID != start.ID || complete.CommandStatus != "completed" ||
		complete.ExitCode == nil || *complete.ExitCode != 0 || complete.Failed ||
		complete.Truncated || complete.Output != "" {
		t.Fatalf("wrong terminal result: %+v", complete)
	}
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"u","item":{"type":"commandExecution","id":"declined","status":"declined","exitCode":null,"aggregatedOutput":null}}}`)
	if len(c.events) != 1 {
		t.Fatalf("wrong declined count: %d", len(c.events))
	}
	if declined := <-c.events; declined.CommandStatus != "declined" || declined.ExitCode != nil || !declined.Failed {
		t.Fatalf("wrong declined result: %+v", declined)
	}
}

func TestCommandPolicyUsesEachCurrentCodexPreset(t *testing.T) {
	for _, test := range []struct{ mode, approval, sandbox string }{
		{"read-only", "on-request", "readOnly"},
		{"workspace-write", "on-request", "workspaceWrite"},
		{"danger-full-access", "never", "dangerFullAccess"},
	} {
		t.Run(test.mode, func(t *testing.T) {
			c := parityFixture()
			defer c.stop()
			c.turn = nil
			c.waiting = make(map[int64]chan rpcMessage)
			if err := c.SetPermissionMode(t.Context(), test.mode); err != nil {
				t.Fatal(err)
			}
			sent := make(chan error, 1)
			go func() {
				sent <- c.Send(t.Context(), drivers.Message{Text: "synthetic transport fixture"})
			}()
			req := nextWireMessage(t, c)
			var params struct {
				ApprovalPolicy string
				SandboxPolicy  struct{ Type string }
			}
			c.receive(rpcMessage{ID: req.ID, Result: json.RawMessage(`{"turn":{"id":"v"}}`)})
			if err := <-sent; err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(req.Params, &params); err != nil || req.Method != "turn/start" ||
				params.ApprovalPolicy != test.approval || params.SandboxPolicy.Type != test.sandbox {
				t.Fatalf("incorrect policy for %s: %s", test.mode, req.Params)
			}
		})
	}
}
