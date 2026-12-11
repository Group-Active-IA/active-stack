package codex

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestModelCatalogUsesAppServerPaginationAndVisibleSlugs(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ACTIVE_STACK_TEST_CODEX_APP_SERVER", "catalog")
	models, err := New(binary).ListModels(t.Context())
	want := []drivers.ModelOption{
		{ID: "fixture-model", Name: "Fixture", IsDefault: true, DefaultEffort: "low",
			Efforts: []drivers.EffortOption{{ID: "low", Description: "Fast"}, {ID: "high"}}},
		{ID: "second-model", Name: "Second", Efforts: []drivers.EffortOption{}},
	}
	if err != nil || !reflect.DeepEqual(models, want) {
		t.Fatalf("models = %+v, err = %v", models, err)
	}
}

func TestModelCatalogStopsOnRepeatedCursor(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ACTIVE_STACK_TEST_CODEX_APP_SERVER", "catalog-repeat")
	models, err := New(binary).ListModels(t.Context())
	if models != nil || !errors.Is(err, drivers.ErrProtocol) {
		t.Fatalf("models = %v, err = %v", models, err)
	}
}

func TestSelectedModelAndEffortUseThreadAndTurnOverrides(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		fixture string
		model   string
		effort  string
	}{
		{fixture: "selected", model: "canonical-model", effort: "high"},
		{fixture: "unconfirmed-effort", model: "canonical-model"},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			t.Setenv("ACTIVE_STACK_TEST_CODEX_APP_SERVER", tc.fixture)
			session, err := New(binary).StartWithSelection(t.Context(), drivers.SessionSpec{Directory: t.TempDir()},
				drivers.ModelSelection{Model: "fixture-model", Effort: "high"})
			if err != nil {
				t.Fatal(err)
			}
			defer session.Close()
			details := session.(drivers.DescribedSession).Details()
			if details.Model != tc.model || details.Effort != tc.effort {
				t.Fatalf("details = %+v", details)
			}
			if err := session.Send(t.Context(), drivers.Message{Text: "fixture"}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestStartUsesAppServerProtocol(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDECODE", "fixture")
	t.Setenv("CLAUDE_CODE_CHILD_SESSION", "fixture")
	t.Setenv("OPENAI_API_KEY", "fixture")
	t.Setenv("ACTIVE_STACK_TEST_CODEX_APP_SERVER", "compatible")
	session, err := New(binary).Start(t.Context(), drivers.SessionSpec{Directory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	conversation := session.(*conversation)
	if conversation.thread != "fixture-thread" || conversation.modelName != "fixture-model" {
		t.Fatalf("unexpected thread %q or model %q", conversation.thread, conversation.modelName)
	}
	if got := conversation.Details().Effort; got != "low" {
		t.Fatalf("default effort = %q; expected app-server's confirmed default", got)
	}
	if err := session.Send(t.Context(), drivers.Message{Text: "fixture"}); err != nil {
		t.Fatalf("turn with the agent's defaults: %v", err)
	}
}

func TestStartReportsSafeDiagnostic(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		fixture string
		want    error
	}{
		{"invalid-protocol", drivers.ErrProtocol},
		{"subscription-required", drivers.ErrSubscription},
		{"unsafe-session", drivers.ErrSessionPolicy},
	} {
		t.Run(test.fixture, func(t *testing.T) {
			t.Setenv("ACTIVE_STACK_TEST_CODEX_APP_SERVER", test.fixture)
			session, err := New(binary).Start(t.Context(), drivers.SessionSpec{Directory: t.TempDir()})
			if session != nil || !errors.Is(err, test.want) || !errors.Is(err, drivers.ErrUnavailable) {
				t.Fatalf("expected %v, got %v %v", test.want, session, err)
			}
		})
	}
}

func TestMain(m *testing.M) {
	fixture := os.Getenv("ACTIVE_STACK_TEST_CODEX_APP_SERVER")
	if fixture != "" && len(os.Args) > 1 {
		switch os.Args[1] {
		case "--version":
			// Release metadata alone says nothing about protocol compatibility.
			_, _ = os.Stdout.WriteString("codex-cli 0.167.1\n")
			os.Exit(0)
		case "app-server":
			os.Exit(runAppServerFixture(fixture))
		}
	}
	os.Exit(m.Run())
}

func runAppServerFixture(fixture string) int {
	if os.Getenv("CLAUDECODE") != "" || os.Getenv("CLAUDE_CODE_CHILD_SESSION") != "" || os.Getenv("OPENAI_API_KEY") != "" {
		return 1
	}
	cwd, err := os.Getwd()
	if err != nil {
		return 1
	}
	scan := bufio.NewScanner(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)
	for scan.Scan() {
		var request rpcMessage
		if json.Unmarshal(scan.Bytes(), &request) != nil {
			return 1
		}
		var result any
		switch request.Method {
		case "initialize":
			result = map[string]string{"userAgent": "fixture"}
			if fixture == "invalid-protocol" {
				result = nil
			}
		case "initialized":
			continue
		case "account/read":
			if fixture == "subscription-required" {
				result = map[string]any{"account": nil}
			} else {
				result = map[string]any{"account": map[string]string{"type": "chatgpt"}}
			}
		case "model/list":
			var params struct {
				Cursor        string
				IncludeHidden bool
				Limit         int
			}
			if json.Unmarshal(request.Params, &params) != nil || params.IncludeHidden || params.Limit < 1 {
				return 1
			}
			if params.Cursor == "" {
				result = map[string]any{"nextCursor": "page-two", "data": []any{
					map[string]any{"id": "metadata-id", "model": "fixture-model", "displayName": "Fixture", "isDefault": true,
						"defaultReasoningEffort": "low", "supportedReasoningEfforts": []any{
							map[string]string{"reasoningEffort": "low", "description": "Fast"},
							map[string]string{"reasoningEffort": "high"},
						}},
					map[string]any{"model": "hidden", "hidden": true},
				}}
			} else if params.Cursor == "page-two" {
				page := map[string]any{"data": []any{
					map[string]string{"model": "fixture-model"},
					map[string]string{"model": "second-model", "displayName": "Second", "defaultReasoningEffort": "unknown"},
				}}
				if fixture == "catalog-repeat" {
					page["nextCursor"] = "page-two"
				}
				result = page
			} else {
				return 1
			}
		case "thread/start":
			var params struct {
				Cwd, ApprovalPolicy, Sandbox, ApprovalsReviewer, Model string
				Config                                                 map[string]string
			}
			if json.Unmarshal(request.Params, &params) != nil || params.Cwd != cwd ||
				params.ApprovalPolicy != "on-request" || params.Sandbox != "read-only" || params.ApprovalsReviewer != "user" {
				return 1
			}
			model, effort := "fixture-model", "low"
			if fixture == "selected" || fixture == "unconfirmed-effort" {
				if params.Model != "fixture-model" || !reflect.DeepEqual(params.Config, map[string]string{"model_reasoning_effort": "high"}) {
					return 1
				}
				model = "canonical-model"
				if fixture == "selected" {
					effort = "high"
				}
			} else if params.Model != "" || params.Config != nil {
				return 1
			}
			sandbox := "readOnly"
			if fixture == "unsafe-session" {
				sandbox = "dangerFullAccess"
			}
			result = map[string]any{
				"cwd": cwd, "model": model, "approvalPolicy": "on-request", "approvalsReviewer": "user",
				"sandbox": map[string]any{"type": sandbox, "networkAccess": false},
				"thread":  map[string]string{"id": "fixture-thread"}, "reasoningEffort": effort,
			}
		case "skills/list":
			result = map[string]any{"data": []any{}}
		case "collaborationMode/list":
			result = map[string]any{"data": []any{}}
		case "turn/start":
			var params struct{ ThreadID, Effort string }
			effort := ""
			if fixture == "selected" || fixture == "unconfirmed-effort" {
				effort = "high"
			}
			if json.Unmarshal(request.Params, &params) != nil || params.ThreadID != "fixture-thread" || params.Effort != effort {
				return 1
			}
			result = map[string]any{"turn": map[string]string{"id": "fixture-turn"}}
			if fixture == "image-echo" {
				turn := map[string]string{"id": "fixture-turn", "status": "completed"}
				_ = encoder.Encode(map[string]any{"id": request.ID, "result": result})
				_ = encoder.Encode(map[string]any{"method": "turn/started", "params": map[string]any{"threadId": "fixture-thread", "turn": turn}})
				// The native server echoes the image in both item notifications.
				input := []map[string]string{{"type": "image", "url": "data:image/png;base64," + strings.Repeat("A", 2<<20)}}
				for _, method := range []string{"item/started", "item/completed"} {
					_ = encoder.Encode(map[string]any{"method": method, "params": map[string]any{
						"threadId": "fixture-thread", "turnId": "fixture-turn",
						"item": map[string]any{"id": "user", "type": "userMessage", "content": input},
					}})
				}
				_ = encoder.Encode(map[string]any{"method": "item/completed", "params": map[string]any{
					"threadId": "fixture-thread", "turnId": "fixture-turn",
					"item": map[string]string{"id": "reply", "type": "agentMessage", "text": "figuras visibles"},
				}})
				_ = encoder.Encode(map[string]any{"method": "turn/completed", "params": map[string]any{"threadId": "fixture-thread", "turn": turn}})
				continue
			}
			if fixture == "noisy-turn" {
				// The reply, then a line that is not JSON, a huge tool result and the end of the turn.
				turn := map[string]string{"id": "fixture-turn", "status": "completed"}
				_ = encoder.Encode(map[string]any{"id": request.ID, "result": result})
				_, _ = os.Stdout.WriteString("aviso suelto del programa\n")
				_ = encoder.Encode(map[string]any{"method": "item/completed", "params": map[string]any{
					"threadId": "fixture-thread", "turnId": "fixture-turn",
					"item": map[string]string{"id": "big", "type": "commandExecution", "aggregatedOutput": strings.Repeat("x", 1_200_000)}}})
				_ = encoder.Encode(map[string]any{"method": "turn/started", "params": map[string]any{"threadId": "fixture-thread", "turn": turn}})
				_ = encoder.Encode(map[string]any{"method": "turn/completed", "params": map[string]any{"threadId": "fixture-thread", "turn": turn}})
				continue
			}
		default:
			return 1
		}
		if encoder.Encode(map[string]any{"id": request.ID, "result": result}) != nil {
			return 1
		}
	}
	return 0
}

func TestOversizedAndUnreadableLinesDoNotEndTheChat(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ACTIVE_STACK_TEST_CODEX_APP_SERVER", "noisy-turn")
	session, err := New(binary).Start(t.Context(), drivers.SessionSpec{Directory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if err := session.Send(t.Context(), drivers.Message{Text: "hola"}); err != nil {
		t.Fatal(err)
	}
	warnings := 0
	deadline := time.After(10 * time.Second)
	for {
		select {
		case event, open := <-session.Events():
			switch {
			case !open:
				t.Fatal("the chat ended")
			case event.Type == "protocol.warning":
				warnings++
			case event.Type == "turn.completed":
				if warnings != 2 {
					t.Fatalf("warnings = %d", warnings)
				}
				return
			}
		case <-deadline:
			t.Fatal("the turn did not complete")
		}
	}
}

func TestLargeImageEchoLeavesTurnIntact(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ACTIVE_STACK_TEST_CODEX_APP_SERVER", "image-echo")
	session, err := New(binary).Start(t.Context(), drivers.SessionSpec{Directory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if err := session.Send(t.Context(), drivers.Message{Text: "describí las figuras"}); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(10 * time.Second)
	answered := false
	for {
		select {
		case event, open := <-session.Events():
			switch {
			case !open:
				t.Fatal("the chat ended")
			case event.Type == "protocol.warning":
				t.Fatal("image echo reported as dropped output")
			case event.Type == "assistant.completed":
				answered = event.Text == "figuras visibles"
			case event.Type == "turn.completed":
				if !answered {
					t.Fatal("expected the assistant result after the media echo")
				}
				return
			}
		case <-deadline:
			t.Fatal("the turn did not complete")
		}
	}
}
