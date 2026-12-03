package codex

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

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
		case "thread/start":
			var params struct{ Cwd, ApprovalPolicy, Sandbox, ApprovalsReviewer string }
			if json.Unmarshal(request.Params, &params) != nil || params.Cwd != cwd ||
				params.ApprovalPolicy != "on-request" || params.Sandbox != "read-only" || params.ApprovalsReviewer != "user" {
				return 1
			}
			sandbox := "readOnly"
			if fixture == "unsafe-session" {
				sandbox = "dangerFullAccess"
			}
			result = map[string]any{
				"cwd": cwd, "model": "fixture-model", "approvalPolicy": "on-request", "approvalsReviewer": "user",
				"sandbox": map[string]any{"type": sandbox, "networkAccess": false},
				"thread":  map[string]string{"id": "fixture-thread"},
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
