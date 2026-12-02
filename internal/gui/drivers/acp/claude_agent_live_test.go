package acp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestLiveClaudeAgentACP(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_TEST_CLAUDE_AGENT_ACP") != "1" {
		t.Skip("requires OpenCode v2 with Claude Agent connected to a subscription")
	}
	model := os.Getenv("ACTIVE_STACK_TEST_ACP_MODEL")
	if !strings.HasPrefix(model, "claude-agent/") || model == "claude-agent/" {
		t.Fatal("set ACTIVE_STACK_TEST_ACP_MODEL to the exact claude-agent/<model> ID")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	env := make([]string, 0)
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(name) {
		case "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_BASE_URL",
			"CLAUDE_CODE_OAUTH_TOKEN", "CLAUDE_CODE_USE_VERTEX", "CLAUDE_CODE_USE_BEDROCK",
			"CLAUDE_CODE_USE_FOUNDRY", "OPENAI_API_KEY":
			continue
		}
		env = append(env, entry)
	}
	dir := t.TempDir()
	version := exec.CommandContext(ctx, "opencode", "--version")
	version.Dir, version.Env = dir, env
	out, err := version.Output()
	v := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(string(out)), "opencode "), "v")
	t.Logf("opencode --version: %q", v)
	if err != nil || !strings.HasPrefix(v, "2.") {
		t.Fatalf("OpenCode v2 is required: %v", err)
	}
	const rules = `{"permissions":[{"action":"*","resource":"*","effect":"deny"},{"action":"edit","resource":"*","effect":"ask"},{"action":"external_directory","resource":"*","effect":"deny"}]}`
	if err := os.WriteFile(filepath.Join(dir, "opencode.jsonc"), []byte(rules), 0600); err != nil {
		t.Fatal(err)
	}
	selection := make(chan error, 1)
	driver := &Driver{
		modelForVerification: model, verificationResult: selection,
		command: func(life context.Context) *exec.Cmd {
			cmd := exec.CommandContext(life, "opencode", "acp")
			cmd.Env = env
			return cmd
		},
	}
	s, err := driver.Start(ctx, drivers.SessionSpec{Directory: dir})
	if err != nil {
		select {
		case selectionErr := <-selection:
			t.Fatalf("opencode acp model %q: %v", model, selectionErr)
		default:
			t.Fatalf("opencode acp initialize/session/new: %v", err)
		}
	}
	defer s.Close()
	t.Logf("opencode acp confirmed model %q", model)
	for _, tc := range []struct {
		file     string
		marker   string
		decision drivers.Decision
	}{
		{"gui23-approve.txt", "GUI23-APPROVE", drivers.Allow},
		{"gui23-deny.txt", "GUI23-DENY", drivers.Deny},
	} {
		msg := fmt.Sprintf("Use the file write tool to create only %s with exactly %s and a newline. Do not use shell or retry after rejection. Report your result.", tc.file, tc.marker)
		t.Logf("message: %s", msg)
		if err := s.Send(ctx, drivers.Message{Text: msg}); err != nil {
			t.Fatal(err)
		}
		var requestID string
		resolved, responded, complete, cancelled := false, false, false, false
		for !complete {
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case e, ok := <-s.Events():
				if !ok {
					t.Fatal("ACP session closed before turn completed")
				}
				switch e.Type {
				case "approval.requested":
					a := e.Approval
					if requestID != "" || a == nil || a.ID == "" || a.Path != tc.file || a.Operation != drivers.CreateFile ||
						a.Before != "" || strings.TrimSpace(a.After) != tc.marker {
						t.Fatal("unexpected file approval or diff")
					}
					if _, err := os.Stat(filepath.Join(dir, tc.file)); !errors.Is(err, os.ErrNotExist) {
						t.Fatalf("file already present before decision: %v", err)
					}
					requestID = a.ID
					t.Logf("diff: create %s with %q; decision: %s", a.Path, a.After, tc.decision)
					if err := s.Decide(ctx, a.ID, tc.decision); err != nil {
						t.Fatal(err)
					}
				case "approval.resolved":
					resolved = requestID != "" && e.RequestID == requestID && e.Decision == tc.decision
				case "assistant.completed":
					responded = strings.TrimSpace(e.Text) != ""
					t.Logf("assistant: %s", e.Text)
				case "turn.completed":
					complete = true
				case "turn.cancelled":
					if tc.decision != drivers.Deny || !resolved {
						t.Fatal("ACP cancelled before the expected rejection was resolved")
					}
					t.Log("ACP cancelled the turn after rejecting the requested edit")
					cancelled, complete = true, true
				case "turn.failed":
					t.Fatalf("%s: %s", e.Type, e.Reason)
				}
			}
		}
		if requestID == "" || !resolved {
			t.Fatalf("incomplete permission evidence: requested=%t resolved=%t", requestID != "", resolved)
		}
		data, err := os.ReadFile(filepath.Join(dir, tc.file))
		if tc.decision == drivers.Allow && (err != nil || strings.TrimSpace(string(data)) != tc.marker) ||
			tc.decision == drivers.Deny && !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unexpected on-disk result for %s: %v", tc.file, err)
		}
		t.Logf("disk check passed for %s", tc.file)
		if !responded {
			// Approved criterion: only a rejected turn that ACP cancelled without
			// text may be answered by a follow-up message in the same session.
			if tc.decision != drivers.Deny || !cancelled {
				t.Fatalf("response criterion not met for %s: no assistant response; the decision and disk result were verified", tc.file)
			}
			t.Logf("rejected turn for %s ended with stopReason cancelled and no assistant text", tc.file)
			liveFollowUp(ctx, t, s, dir, tc.file)
		}
	}
}

// liveFollowUp sends one explicit follow-up turn in the same session after a
// rejected turn ended without text. It fails if the turn asks for any permission,
// does not end normally, returns no assistant text, or if the rejected file
// appears. Its text is the answer of a LATER turn; the rejected turn itself
// ended without text.
func liveFollowUp(ctx context.Context, t *testing.T, s drivers.Session, dir, file string) {
	t.Helper()
	msg := "Do not use any tool and do not write any file. In one sentence, tell me whether the previous write request was carried out."
	t.Logf("follow-up message (later turn, same session): %s", msg)
	if err := s.Send(ctx, drivers.Message{Text: msg}); err != nil {
		t.Fatalf("follow-up could not be sent: %v", err)
	}
	var text string
	for done := false; !done; {
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case e, ok := <-s.Events():
			if !ok {
				t.Fatal("ACP session closed during the follow-up turn")
			}
			switch e.Type {
			case "approval.requested":
				t.Fatal("the follow-up turn asked for a permission")
			case "assistant.completed":
				text = e.Text
			case "turn.completed":
				done = true
			case "turn.failed", "turn.cancelled":
				t.Fatalf("follow-up %s: %s", e.Type, e.Reason)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(dir, file)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("%s exists after the follow-up turn: %v", file, err)
	}
	if strings.TrimSpace(text) == "" {
		t.Fatal("the follow-up turn returned no assistant text")
	}
	t.Logf("follow-up assistant text (later turn; the rejected turn had none): %s", text)
	t.Logf("disk check after follow-up passed for %s", file)
}
