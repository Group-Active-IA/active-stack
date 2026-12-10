package codex

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestMCPInspectionUsesOnlyTheBoundThreadAndObservedCalls(t *testing.T) {
	c := parityFixture()
	bound := c.thread
	c.thread = ""
	receiveJSON(t, c, `{"method":"mcpServer/startupStatus/updated","params":{"threadId":"t","name":"engram","status":"ready"}}`)
	receiveJSON(t, c, `{"method":"mcpServer/startupStatus/updated","params":{"threadId":"foreign","name":"foreign","status":"ready"}}`)
	c.thread = bound
	receiveJSON(t, c, `{"method":"mcpServer/startupStatus/updated","params":{"threadId":"t","name":"figma","status":"failed","failureReason":"reauthenticationRequired","error":"sensitive detail"}}`)
	receiveJSON(t, c, `{"method":"mcpServer/startupStatus/updated","params":{"threadId":"t","name":"drive","status":"failed"}}`)
	receiveJSON(t, c, `{"method":"mcpServer/startupStatus/updated","params":{"threadId":"t","name":"clickup","status":"cancelled"}}`)
	receiveJSON(t, c, `{"method":"item/started","params":{"threadId":"t","turnId":"u","item":{"type":"mcpToolCall","server":"engram","tool":"search","arguments":{"secret":"sensitive detail"}}}}`)
	receiveJSON(t, c, `{"method":"item/started","params":{"threadId":"t","turnId":"old","item":{"type":"mcpToolCall","server":"old","tool":"search"}}}`)

	got, err := c.MCPInventory()
	if err != nil || len(got.Servers) != 4 || len(c.send) != 0 {
		t.Fatalf("inventory = %+v, err = %v", got, err)
	}
	for i, want := range []struct{ name, status string }{
		{"clickup", "disconnected"}, {"drive", "failed"}, {"engram", "ready"}, {"figma", "authenticationRequired"},
	} {
		server := got.Servers[i]
		if server.Name != want.name || server.Status != want.status {
			t.Fatalf("server %d = %+v, want %+v", i, server, want)
		}
	}
	if !slices.Equal(got.Servers[2].Tools, []string{"search"}) {
		t.Fatalf("unexpected tool list: %+v", got.Servers[2])
	}
	raw, err := json.Marshal(got)
	if err != nil || strings.Contains(string(raw), "sensitive") || strings.Contains(string(raw), "foreign") {
		t.Fatal("inventory leaked protocol data outside its scope")
	}
	got.Servers[2].Tools[0] = "changed"
	next, err := c.MCPInventory()
	if err != nil || next.Servers[2].Tools[0] != "search" {
		t.Fatalf("snapshot changed observations: %+v, %v", next, err)
	}
}

func TestMCPInspectionReportsItsStorageLimit(t *testing.T) {
	c := parityFixture()
	for i := range maxServers + 1 {
		receiveJSON(t, c, fmt.Sprintf(`{"method":"mcpServer/startupStatus/updated","params":{"threadId":"t","name":"mock_%d","status":"ready"}}`, i))
	}
	got, err := c.MCPInventory()
	if err != nil || len(got.Servers) != maxServers || !got.Truncated {
		t.Fatalf("uncapped inventory: %+v, %v", got, err)
	}
}

func TestMemoryInspectionUsesOnlyNativeReadiness(t *testing.T) {
	for _, fixture := range []struct {
		name, result, failure string
		wantReady             bool
		wantThreads           uint32
		wantErr               error
	}{
		{name: "ready", result: `{"v2Ready":true,"v2ConsolidatedThreads":20,"raw":"sensitive"}`, wantReady: true, wantThreads: 20},
		{name: "not ready", result: `{"v2Ready":false,"v2ConsolidatedThreads":0}`},
		{name: "unsupported", failure: `{"code":-32601,"message":"sensitive"}`, wantErr: drivers.ErrUnsupported},
		{name: "unknown native method", failure: "{\"code\":-32600,\"message\":\"Invalid request: unknown variant `memory/status`, expected one of ...\"}", wantErr: drivers.ErrUnsupported},
		{name: "invalid parameters", failure: `{"code":-32600,"message":"Invalid request: missing field"}`, wantErr: drivers.ErrUnavailable},
		{name: "failure", failure: `{"code":-32603,"message":"sensitive"}`, wantErr: drivers.ErrUnavailable},
		{name: "missing required data", result: `{"v2ConsolidatedThreads":0}`, wantErr: drivers.ErrProtocol},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			c := parityFixture()
			c.waiting = make(map[int64]chan rpcMessage)
			done := make(chan struct{})
			go func() {
				defer close(done)
				req := <-c.send
				wire := req.(map[string]any)
				if wire["method"] != memoryStatusMethod || wire["params"] != (struct{}{}) {
					t.Error("unexpected memory operation")
				}
				id, _ := json.Marshal(wire["id"])
				c.receive(rpcMessage{ID: id, Result: json.RawMessage(fixture.result), Error: json.RawMessage(fixture.failure)})
			}()
			memory, err := c.NativeMemory(t.Context())
			<-done
			if !errors.Is(err, fixture.wantErr) || memory.Ready != fixture.wantReady || memory.ConsolidatedThreads != fixture.wantThreads {
				t.Fatalf("native memory = %+v, %v", memory, err)
			}
		})
	}
}

func TestCodexSkillDescriptionsComeFromTheInvocableSkill(t *testing.T) {
	c := parityFixture()
	c.skillsReady = make(chan struct{})
	c.waiting = make(map[int64]chan rpcMessage)
	done := make(chan struct{})
	go func() {
		defer close(done)
		c.loadSkills()
	}()
	req := (<-c.send).(map[string]any)
	id, _ := json.Marshal(req["id"])
	c.receive(rpcMessage{ID: id, Result: json.RawMessage(`{"data":[{"skills":[
		{"name":"ready","enabled":true,"path":"skill/SKILL.md","description":"Full\nPrivate body","shortDescription":"Short"},
		{"name":"fallback","enabled":true,"path":"other/SKILL.md","description":"Public first line\nPrivate body"},
		{"name":"disabled","enabled":false,"path":"disabled/SKILL.md","description":"Private"}
	]}]}`)})
	<-done
	if got := (<-c.events).Catalog; len(got.Skills) != 2 || got.Descriptions["ready"] != "Short" ||
		got.Descriptions["fallback"] != "Public first line" || got.Descriptions["disabled"] != "" {
		t.Fatalf("skills = %+v", got)
	}
}
