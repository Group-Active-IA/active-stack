package codex

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func nextSubagentJobs(t *testing.T, c *conversation) []drivers.Job {
	t.Helper()
	timeout := time.After(time.Second)
	for {
		select {
		case event := <-c.events:
			if event.Type == "background.updated" {
				return event.Jobs
			}
		case <-timeout:
			t.Fatal("no subagent snapshot")
			return nil
		}
	}
}

func replyChildMetadata(t *testing.T, c *conversation, wire rpcMessage, child, parent, directory string) {
	t.Helper()
	var input struct {
		ThreadID     string
		IncludeTurns bool
	}
	if wire.Method != "thread/read" || json.Unmarshal(wire.Params, &input) != nil ||
		input.ThreadID != child || input.IncludeTurns {
		t.Fatalf("metadata read did not target the observed child: %+v", wire)
	}
	response, err := json.Marshal(map[string]any{"thread": map[string]any{
		"id": child, "parentThreadId": parent, "cwd": directory, "agentNickname": "Volta",
		"source": map[string]any{"subAgent": map[string]any{"thread_spawn": map[string]string{
			"agent_path": "/root/synthetic_task",
		}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	c.receive(rpcMessage{ID: wire.ID, Result: response})
}

func TestSubagentLiveAttemptKeepsItsStatusAndResultAcrossParentCompletion(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	c.waiting = make(map[int64]chan rpcMessage)
	c.dir = t.TempDir()
	receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"child","turn":{"id":"first"}}}`)
	request := nextWireMessage(t, c)
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"child","turnId":"first","item":{"id":"reply","type":"agentMessage","text":"Hijo aprobado"}}}`)
	receiveJSON(t, c, `{"method":"turn/completed","params":{"threadId":"t","turn":{"id":"u","status":"completed"}}}`)
	if event := <-c.events; event.Type != "turn.completed" {
		t.Fatalf("parent completion was altered: %+v", event)
	}
	replyChildMetadata(t, c, request, "child", "t", c.dir)
	jobs := nextSubagentJobs(t, c)
	if len(jobs) != 1 || jobs[0].Description != "/root/synthetic_task" ||
		jobs[0].Subagent.Name != "Volta" || !jobs[0].Subagent.Openable ||
		len(jobs[0].Subagent.Transcript) != 1 || jobs[0].Subagent.Transcript[0] != "Hijo aprobado" {
		t.Fatalf("unexpected snapshot: %+v", jobs)
	}
	receiveJSON(t, c, `{"method":"turn/completed","params":{"threadId":"child","turn":{"id":"first","status":"completed"}}}`)
	if got := nextSubagentJobs(t, c)[0].Subagent.Status; got != "completed" {
		t.Fatalf("child did not complete: %s", got)
	}
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"child","turnId":"first","item":{"id":"late","type":"agentMessage","text":"obsoleto"}}}`)
	if len(c.events) != 0 {
		t.Fatal("late message changed a completed attempt")
	}
}

func TestSubagentForeignMessagesNeverAppearBeforeMetadataAndCannotLeakOnMismatch(t *testing.T) {
	for _, mismatch := range []string{"parent", "directory"} {
		t.Run(mismatch, func(t *testing.T) {
			c := parityFixture()
			defer c.stop()
			c.waiting = make(map[int64]chan rpcMessage)
			c.dir = t.TempDir()
			receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"wrong","turn":{"id":"foreign"}}}`)
			request := nextWireMessage(t, c)
			receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"wrong","turnId":"foreign","item":{"id":"foreign-result","type":"agentMessage","text":"private elsewhere"}}}`)
			// A parent tool notification cannot authorize a child transcript.
			receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"u","item":{"id":"call","type":"collabAgentToolCall","tool":"spawnAgent","status":"completed","senderThreadId":"t","receiverThreadIds":["wrong"],"prompt":"Declared task","agentsStates":{}}}}`)
			check := func() {
				t.Helper()
				jobs := nextSubagentJobs(t, c)
				wire, err := json.Marshal(jobs)
				if err != nil || len(jobs) != 1 || jobs[0].Subagent.Openable || len(jobs[0].Subagent.Transcript) != 0 ||
					strings.Contains(string(wire), "private") || strings.Contains(string(wire), "Declared task") {
					t.Fatalf("unexpected cross-thread data: %+v", jobs)
				}
			}
			check()
			parent, dir := "t", c.dir
			if mismatch == "parent" {
				parent = "some-other-chat"
			} else {
				dir = t.TempDir()
			}
			replyChildMetadata(t, c, request, "wrong", parent, dir)
			check()
			receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"wrong","turnId":"foreign","item":{"id":"foreign-late","type":"agentMessage","text":"late elsewhere"}}}`)
			if len(c.events) != 0 || len(c.send) != 0 {
				t.Fatal("unverified child still reached the chat")
			}
		})
	}
}

func TestSubagentAttemptsRemainSeparateAndStopTrackingWithTheirParent(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	c.waiting = make(map[int64]chan rpcMessage)
	c.dir = t.TempDir()
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"u","item":{"id":"first-call","type":"collabAgentToolCall","tool":"spawnAgent","status":"completed","senderThreadId":"t","receiverThreadIds":["first-child"],"prompt":"Misma tarea","agentsStates":{"first-child":{"status":"errored","message":"primer error"}}}}}`)
	first := nextSubagentJobs(t, c)[0]
	wireJob, err := json.Marshal(first)
	if err != nil || first.Subagent.Status != "failed" || strings.Contains(string(wireJob), "primer error") ||
		strings.Contains(string(wireJob), "Misma tarea") {
		t.Fatalf("first attempt did not stay within the reported status: %+v", first.Subagent)
	}
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"u","item":{"id":"second-call","type":"collabAgentToolCall","tool":"spawnAgent","status":"completed","senderThreadId":"t","receiverThreadIds":["second-child"],"prompt":"Misma tarea","agentsStates":{"second-child":{"status":"running"}}}}}`)
	second := nextSubagentJobs(t, c)
	if len(second) != 2 || second[1].Subagent.Attempt == first.Subagent.Attempt {
		t.Fatalf("retried task merged into old attempt: %+v", second)
	}
	receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"second-child","turn":{"id":"second-turn"}}}`)
	wire := nextWireMessage(t, c)
	replyChildMetadata(t, c, wire, "second-child", "t", c.dir)
	if got := nextSubagentJobs(t, c)[1].Subagent; !got.Openable || got.Status != "running" {
		t.Fatalf("running attempt: %+v", got)
	}
	receiveJSON(t, c, `{"method":"turn/completed","params":{"threadId":"t","turn":{"id":"u","status":"interrupted"}}}`)
	jobs := nextSubagentJobs(t, c)
	if jobs[0].Subagent.Status != "failed" || jobs[1].Subagent.Status != "detached" {
		t.Fatalf("interruption changed the wrong attempt: %+v / %+v", jobs[0].Subagent, jobs[1].Subagent)
	}
	if event := <-c.events; event.Type != "turn.cancelled" {
		t.Fatalf("parent event: %+v", event)
	}
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"second-child","turnId":"second-turn","item":{"id":"late-item","type":"agentMessage","text":"resultado tardío"}}}`)
	receiveJSON(t, c, `{"method":"turn/completed","params":{"threadId":"second-child","turn":{"id":"second-turn","status":"completed"}}}`)
	if len(c.events) != 0 {
		t.Fatal("late child events mutated an interrupted parent")
	}
	// A new parent turn still ignores the cancelled attempt. An explicit
	// follow-up, however, permits observing a different turn of that child.
	c.turn = newTurn()
	c.turn.identify("v")
	receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"second-child","turn":{"id":"second-turn"}}}`)
	receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"unseen-child","turn":{"id":"unassignable-turn"}}}`)
	if len(c.send) != 0 || len(c.events) != 0 {
		t.Fatal("old or ambiguous child was attached to an unrelated parent turn")
	}
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"v","item":{"id":"follow-up","type":"collabAgentToolCall","tool":"followupTask","status":"completed","senderThreadId":"t","receiverThreadIds":["second-child"],"prompt":"Retomar tarea","agentsStates":{"second-child":{"status":"running"}}}}}`)
	nextSubagentJobs(t, c)
	receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"second-child","turn":{"id":"retry-turn"}}}`)
	wire = nextWireMessage(t, c)
	replyChildMetadata(t, c, wire, "second-child", "t", c.dir)
	jobs = nextSubagentJobs(t, c)
	if len(jobs) != 3 || jobs[1].Subagent.Status != "detached" || jobs[2].Subagent.Status != "running" ||
		!jobs[2].Subagent.Openable || jobs[2].Description != "/root/synthetic_task" {
		t.Fatalf("explicit retry did not remain separate: %+v", jobs)
	}
}

func TestSubagentVerificationStaysBoundToTheOriginalChild(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	c.waiting = make(map[int64]chan rpcMessage)
	c.dir = t.TempDir()
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"u","item":{"id":"same-call","type":"collabAgentToolCall","tool":"spawnAgent","status":"completed","senderThreadId":"t","receiverThreadIds":["original"],"prompt":"Trabajo original"}}}`)
	nextSubagentJobs(t, c)
	receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"original","turn":{"id":"original-turn"}}}`)
	wire := nextWireMessage(t, c)
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"u","item":{"id":"same-call","type":"collabAgentToolCall","tool":"spawnAgent","status":"completed","senderThreadId":"t","receiverThreadIds":["other"],"prompt":"Trabajo distinto"}}}`)
	if len(c.events) != 0 {
		t.Fatal("conflicting receiver changed the attempt")
	}
	replyChildMetadata(t, c, wire, "original", "t", c.dir)
	jobs := nextSubagentJobs(t, c)
	if len(jobs) != 1 || jobs[0].Description != "/root/synthetic_task" || !jobs[0].Subagent.Openable {
		t.Fatalf("metadata was not applied to the original binding: %+v", jobs)
	}
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"original","turnId":"original-turn","item":{"id":"real","type":"agentMessage","text":"Resultado correcto"}}}`)
	if got := nextSubagentJobs(t, c)[0].Subagent.Transcript; len(got) != 1 || got[0] != "Resultado correcto" {
		t.Fatalf("missing original result: %q", got)
	}
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"other","turnId":"original-turn","item":{"id":"wrong","type":"agentMessage","text":"Contenido ajeno"}}}`)
	if len(c.events) != 0 {
		t.Fatal("foreign child inherited the original metadata")
	}
	receiveJSON(t, c, `{"method":"turn/completed","params":{"threadId":"original","turn":{"id":"original-turn","status":"failed","error":{"message":"No debe salir en el frame"}}}}`)
	jobs = nextSubagentJobs(t, c)
	wireJob, err := json.Marshal(jobs)
	if err != nil || jobs[0].Subagent.Status != "failed" || strings.Contains(string(wireJob), "No debe salir") {
		t.Fatalf("native failure was not normalized: %+v", jobs[0].Subagent)
	}
}

func TestSubagentDispatchAfterInterruptedOrFailedParent(t *testing.T) {
	const childStarted = `{"method":"turn/started","params":{"threadId":"new-child","turn":{"id":"new-child-turn"}}}`
	const childReply = `{"method":"item/completed","params":{"threadId":"new-child","turnId":"new-child-turn","item":{"id":"answer","type":"agentMessage","text":"Resultado nuevo"}}}`
	const childCompleted = `{"method":"turn/completed","params":{"threadId":"new-child","turn":{"id":"new-child-turn","status":"completed"}}}`
	for _, tc := range []struct{ name, parentEnded, parentEvent, dispatch string }{
		{"v2 after Stop", "interrupted", "turn.cancelled", `{"id":"spawn","type":"subAgentActivity","kind":"started","agentThreadId":"new-child","agentPath":"/root/worker"}`},
		{"v1 after failure", "failed", "turn.failed", `{"id":"spawn","type":"collabAgentToolCall","tool":"spawnAgent","status":"completed","senderThreadId":"t","receiverThreadIds":["new-child"]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, order := range []string{"parent first", "child first"} {
				t.Run(order, func(t *testing.T) {
					c := parityFixture()
					defer c.stop()
					c.waiting = make(map[int64]chan rpcMessage)
					c.dir = t.TempDir()
					receiveJSON(t, c, `{"method":"turn/completed","params":{"threadId":"t","turn":{"id":"u","status":"`+tc.parentEnded+`"}}}`)
					if event := <-c.events; event.Type != tc.parentEvent {
						t.Fatalf("parent event: %+v", event)
					}
					c.turn = newTurn()
					c.turn.identify("next")
					// A late child of the old parent must remain unbound, even if
					// that parent's explicit item also arrives during this turn.
					receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"old-child","turn":{"id":"old-child-turn"}}}`)
					receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"u","item":{"id":"old-spawn","type":"subAgentActivity","kind":"started","agentThreadId":"old-child","agentPath":"/root/old"}}}`)
					if order == "child first" {
						receiveJSON(t, c, childStarted)
						receiveJSON(t, c, childReply)
						receiveJSON(t, c, childCompleted)
					}
					if len(c.events) != 0 || len(c.send) != 0 {
						t.Fatal("unbound child was published or queried")
					}
					currentDispatch := `{"method":"item/completed","params":{"threadId":"t","turnId":"next","item":` + tc.dispatch + `}}`
					receiveJSON(t, c, currentDispatch)
					if jobs := nextSubagentJobs(t, c); len(jobs) != 1 || jobs[0].Subagent.Openable || len(jobs[0].Subagent.Transcript) != 0 {
						t.Fatalf("dispatch surfaced an unverified child: %+v", jobs)
					}
					if order == "parent first" {
						receiveJSON(t, c, childStarted)
						receiveJSON(t, c, childReply)
						receiveJSON(t, c, childCompleted)
					}
					wire := nextWireMessage(t, c)
					replyChildMetadata(t, c, wire, "new-child", "t", c.dir)
					jobs := nextSubagentJobs(t, c)
					if len(jobs) != 1 || !jobs[0].Subagent.Openable || jobs[0].Subagent.Status != "completed" ||
						len(jobs[0].Subagent.Transcript) != 1 || jobs[0].Subagent.Transcript[0] != "Resultado nuevo" {
						t.Fatalf("new child was not restored: %+v", jobs)
					}
				})
			}
		})
	}
}

func TestSubagentDispatchRejectsTwoUnassignedTurnsForSameReceiver(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	c.subagents.requiresBinding = true
	receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"child","turn":{"id":"old"}}}`)
	receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"child","turn":{"id":"new"}}}`)
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"u","item":{"id":"interaction","type":"subAgentActivity","kind":"interacted","agentThreadId":"child","agentPath":"/root/worker"}}}`)
	receiveJSON(t, c, `{"method":"turn/started","params":{"threadId":"child","turn":{"id":"new"}}}`)
	if len(c.send) != 0 || len(c.events) != 0 {
		t.Fatal("an ambiguous child turn was queried or shown")
	}
}
