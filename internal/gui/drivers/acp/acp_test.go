package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func fixtureDriver(scenario string) *Driver {
	return &Driver{command: func(ctx context.Context) *exec.Cmd {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestACPProcess$", "--", scenario)
		cmd.Env = append(os.Environ(), "ACTIVE_STACK_TEST_ACP=1")
		return cmd
	}}
}

func TestACPTransportAndFileDecisions(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	dir := t.TempDir()
	for _, name := range []string{"allow.txt", "deny.txt", "stale.txt", ".env.fixture"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s, err := fixtureDriver("turn").Start(ctx, drivers.SessionSpec{Directory: dir})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got := s.(drivers.DescribedSession).Details(); got.Provider != "fixture" || got.Model != "example" || got.Protocol != "ACP 1" {
		t.Fatalf("model details: %+v", got)
	}
	if err := s.Send(ctx, drivers.Message{Text: "Change the fixture files"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Send(ctx, drivers.Message{Text: "Concurrent message"}); !errors.Is(err, drivers.ErrPending) {
		t.Fatalf("concurrent message: %v", err)
	}
	nextEvent(t, s, "user.message")
	nextEvent(t, s, "turn.started")
	for _, tc := range []struct {
		file      string
		decision  drivers.Decision
		stale     bool
		operation drivers.FileOperation
		before    string
	}{
		{"allow.txt", drivers.Allow, false, drivers.EditFile, "old"},
		{"deny.txt", drivers.Deny, false, drivers.EditFile, "old"},
		{"stale.txt", drivers.Allow, true, drivers.EditFile, "old"},
		{"new.txt", drivers.Allow, false, drivers.CreateFile, ""},
	} {
		event := nextEvent(t, s, "approval.requested")
		approval := event.Approval
		if approval == nil || approval.Path != tc.file || approval.Before != tc.before || approval.After != "new" || approval.Operation != tc.operation {
			t.Fatalf("expected complete scoped diff: %+v", approval)
		}
		if tc.stale {
			if err := os.WriteFile(filepath.Join(dir, tc.file), []byte("changed"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		err := s.Decide(ctx, approval.ID, tc.decision)
		if tc.stale && !errors.Is(err, drivers.ErrRequestGone) || !tc.stale && err != nil {
			t.Fatalf("decision: %v", err)
		}
		want := tc.decision
		if tc.stale {
			want = drivers.Deny
		}
		if got := nextEvent(t, s, "approval.resolved"); got.RequestID != approval.ID || got.Decision != want {
			t.Fatalf("decision event: %+v", got)
		}
		if err := s.Decide(ctx, approval.ID, tc.decision); !errors.Is(err, drivers.ErrRequestGone) {
			t.Fatalf("approval replay: %v", err)
		}
	}
	if got := nextEvent(t, s, "assistant.completed"); got.Text != "Fixture response" {
		t.Fatalf("assistant result: %+v", got)
	}
	nextEvent(t, s, "turn.completed")
	for name, want := range map[string]string{"allow.txt": "new", "deny.txt": "old", "stale.txt": "changed", "new.txt": "new"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(data) != want {
			t.Fatalf("%s: %q %v", name, data, err)
		}
	}

	if err := s.Send(ctx, drivers.Message{Text: "Interrupt this fixture turn"}); err != nil {
		t.Fatal(err)
	}
	nextEvent(t, s, "user.message")
	nextEvent(t, s, "turn.started")
	if err := s.Interrupt(ctx); err != nil {
		t.Fatal(err)
	}
	nextEvent(t, s, "turn.cancelled")
}

func TestPermissionVerificationSelectsClaudeAgent(t *testing.T) {
	for _, scenario := range []string{"select-claude-agent", "change-claude-agent"} {
		t.Run(scenario, func(t *testing.T) { testVerificationModelUpdate(t, scenario) })
	}
}

func testVerificationModelUpdate(t *testing.T, scenario string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	d := fixtureDriver(scenario)
	d.modelForVerification = "claude-agent/fixture"
	d.verificationResult = make(chan error, 1)
	s, err := d.Start(ctx, drivers.SessionSpec{Directory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := <-d.verificationResult; err != nil {
		t.Fatal(err)
	}
	if err := s.Send(ctx, drivers.Message{Text: "Verify config update during a turn"}); err != nil {
		t.Fatal(err)
	}
	nextEvent(t, s, "user.message")
	nextEvent(t, s, "turn.started")
	if scenario == "change-claude-agent" {
		if got := nextEvent(t, s, "turn.failed"); got.Reason != "terminal_required" {
			t.Fatalf("unexpected stop reason: %q", got.Reason)
		}
		return
	}
	if got := nextEvent(t, s, "assistant.completed"); got.Text != "Fixture response after model update" {
		t.Fatalf("unexpected response: %q", got.Text)
	}
	nextEvent(t, s, "turn.completed")
}

func TestACPStartAcceptsProtocolOneFromEarlierClient(t *testing.T) {
	t.Setenv("CLAUDECODE", "fixture")
	t.Setenv("CLAUDE_CODE_CHILD_SESSION", "fixture")
	s, err := fixtureDriver("client-version").Start(t.Context(), drivers.SessionSpec{Directory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got := s.(drivers.DescribedSession).Details(); got.Protocol != "ACP 1" || got.Provider != "fixture" {
		t.Fatalf("session details: %+v", got)
	}
}

func TestACPStartupFallback(t *testing.T) {
	for _, test := range []struct {
		scenario string
		want     error
	}{
		{"claude-agent", drivers.ErrSessionPolicy},
		{"no-model", drivers.ErrSessionPolicy},
		{"version", drivers.ErrProtocol},
		{"exited", drivers.ErrProtocol},
		{"silent", drivers.ErrProtocol},
	} {
		t.Run(test.scenario, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if test.scenario == "silent" {
				cancelTimer := time.AfterFunc(100*time.Millisecond, cancel)
				defer cancelTimer.Stop()
			}
			s, err := fixtureDriver(test.scenario).Start(ctx, drivers.SessionSpec{Directory: t.TempDir()})
			if s != nil || !errors.Is(err, test.want) || !errors.Is(err, drivers.ErrUnavailable) {
				t.Fatalf("expected terminal fallback with %v, got %v %v", test.want, s, err)
			}
		})
	}
}

func nextEvent(t *testing.T, s drivers.Session, want string) drivers.Event {
	t.Helper()
	select {
	case got := <-s.Events():
		if got.Type != want {
			t.Fatalf("event %+v, want %s", got, want)
		}
		return got
	case <-time.After(6 * time.Second):
		t.Fatalf("waiting for %s", want)
		return drivers.Event{}
	}
}

func TestACPProcess(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_TEST_ACP") != "1" {
		return
	}
	scenario := os.Args[len(os.Args)-1]
	if scenario == "exited" {
		os.Exit(1)
	}
	scan := bufio.NewScanner(os.Stdin)
	send := func(msg map[string]any) {
		msg["jsonrpc"] = "2.0"
		if err := json.NewEncoder(os.Stdout).Encode(msg); err != nil {
			t.Fatal(err)
		}
	}
	read := func(method string) wireMessage {
		var msg wireMessage
		if !scan.Scan() || json.Unmarshal(scan.Bytes(), &msg) != nil || msg.Method != method {
			t.Fatalf("expected method %q, got %+v", method, msg)
		}
		return msg
	}
	if os.Getenv("CLAUDECODE") != "" || os.Getenv("CLAUDE_CODE_CHILD_SESSION") != "" {
		t.Fatal("inherited Claude session markers")
	}
	init := read("initialize")
	if scenario == "silent" {
		read("never")
	}
	version := 1
	if scenario == "version" {
		version = 2
	}
	agentVersion := "2.4.3"
	if scenario == "client-version" {
		agentVersion = "1.1.0"
	}
	send(map[string]any{"id": init.ID, "result": map[string]any{"protocolVersion": version, "agentInfo": map[string]string{"version": agentVersion}}})
	if scenario == "version" {
		os.Exit(0)
	}
	setup := read("session/new")
	var params struct {
		CWD string `json:"cwd"`
	}
	if err := json.Unmarshal(setup.Params, &params); err != nil || !filepath.IsAbs(params.CWD) {
		t.Fatal("expected absolute working directory")
	}
	options := []configOption{{ID: "model", Category: "model", Current: "fixture/example"}}
	switch scenario {
	case "no-model":
		options = nil
	case "claude-agent":
		options[0].Current = "claude-agent/opus"
	}
	send(map[string]any{"id": setup.ID, "result": map[string]any{"sessionId": "fixture", "configOptions": options}})
	if scenario == "select-claude-agent" || scenario == "change-claude-agent" {
		req := read("session/set_config_option")
		var params struct {
			Session string `json:"sessionId"`
			Config  string `json:"configId"`
			Value   string `json:"value"`
		}
		if json.Unmarshal(req.Params, &params) != nil || params.Session != "fixture" ||
			params.Config != "model" || params.Value != "claude-agent/fixture" {
			t.Fatal("unexpected model selection")
		}
		options[0].Current = params.Value
		send(map[string]any{"id": req.ID, "result": map[string]any{"configOptions": options}})
		prompt := read("session/prompt")
		if scenario == "change-claude-agent" {
			options[0].Current = "claude-agent/other"
		}
		notify := func(update map[string]any) {
			send(map[string]any{"method": "session/update", "params": map[string]any{
				"sessionId": "fixture", "update": update,
			}})
		}
		notify(map[string]any{"sessionUpdate": "config_option_update", "configOptions": options})
		notify(map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]string{
			"type": "text", "text": "Fixture response after model update",
		}})
		send(map[string]any{"id": prompt.ID, "result": map[string]string{"stopReason": "end_turn"}})
		os.Exit(0)
	}

	if scenario != "turn" {
		os.Exit(0)
	}

	prompt := read("session/prompt")
	permission := func(id, kind, file string, old any, want string, withDiff bool) {
		absolute := filepath.Join(params.CWD, file)
		var content []any
		if withDiff {
			content = []any{map[string]any{"type": "diff", "path": absolute, "oldText": old, "newText": "new"}}
		}
		options := []map[string]string{
			{"optionId": "fixture-allow", "kind": "allow_once"},
			{"optionId": "fixture-always", "kind": "allow_always"},
			{"optionId": "fixture-deny", "kind": "reject_once"},
		}
		request := map[string]any{"id": id, "method": "session/request_permission", "params": map[string]any{
			"sessionId": "fixture", "toolCall": map[string]any{"toolCallId": id, "kind": kind, "content": content}, "options": options,
		}}
		send(request)
		if id == "allow-file" {
			send(request)
		}
		answer := read("")
		var result struct {
			Outcome struct {
				Option string `json:"optionId"`
			}
		}
		if json.Unmarshal(answer.Result, &result) != nil || string(answer.ID) != `"`+id+`"` || result.Outcome.Option != want {
			t.Fatalf("permission reply: %+v %s", answer, answer.Result)
		}
		if id == "allow-file" {
			send(request)
		}
		if want == "fixture-allow" {
			if err := os.WriteFile(absolute, []byte("new"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	permission("no-preview", "edit", "allow.txt", "old", "fixture-deny", false)
	permission("terminal", "execute", "allow.txt", "old", "fixture-deny", true)
	permission("unauthorized-directory", "edit", "../not-reviewed.txt", "old", "fixture-deny", true)
	permission("unsupported-partial", "edit", "allow.txt", "ol", "fixture-deny", true)
	permission("excluded-config", "edit", ".env.fixture", "old", "fixture-deny", true)
	permission("allow-file", "edit", "allow.txt", "old", "fixture-allow", true)
	permission("deny-file", "edit", "deny.txt", "old", "fixture-deny", true)
	permission("stale-file", "edit", "stale.txt", "old", "fixture-deny", true)
	permission("new-file", "edit", "new.txt", nil, "fixture-allow", true)
	for _, chunk := range strings.Fields("Fixture response") {
		if chunk == "Fixture" {
			chunk += " "
		}
		send(map[string]any{"method": "session/update", "params": map[string]any{"sessionId": "fixture", "update": map[string]any{
			"sessionUpdate": "agent_message_chunk", "content": map[string]string{"type": "text", "text": chunk},
		}}})
	}
	send(map[string]any{"id": prompt.ID, "result": map[string]any{"stopReason": "end_turn"}})
	second := read("session/prompt")
	read("session/cancel")
	send(map[string]any{"id": second.ID, "result": map[string]any{"stopReason": "cancelled"}})
	os.Exit(0)
}
