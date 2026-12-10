package claude

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func fixture(t *testing.T) (*conversation, *protocolState, string) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	dir := t.TempDir()
	file := filepath.Join(dir, "README.md")
	if err := os.WriteFile(file, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	return &conversation{ctx: ctx, cancel: cancel, directory: dir, edit: true,
			events: make(chan drivers.Event, 10), write: make(chan any, 10), approvalTTL: time.Minute},
		&protocolState{turn: true, seen: make(map[string]bool)}, file
}

func editRequest(t *testing.T, id, path string) wireEvent {
	t.Helper()
	var event wireEvent
	event.Type, event.RequestID = "control_request", id
	event.Request.Subtype, event.Request.Tool = "can_use_tool", "Edit"
	event.Request.Input, _ = json.Marshal(map[string]string{"file_path": path, "old_string": "original", "new_string": "updated"})
	return event
}

func expectDecision(t *testing.T, s *conversation, expect drivers.Decision) {
	t.Helper()
	select {
	case result := <-s.write:
		data, _ := json.Marshal(result)
		if !strings.Contains(string(data), `"behavior":"`+string(expect)+`"`) {
			t.Fatalf("response = %s", data)
		}
		if strings.Contains(string(data), "updatedInput") != (expect == drivers.Allow) {
			t.Fatalf("response input = %s", data)
		}
	default:
		t.Fatal("missing decision")
	}
}

func TestMediatedApprovalFixture(t *testing.T) {
	s, p, file := fixture(t)
	event := editRequest(t, "edit-one", file)
	if !p.decode(s, event) || !p.decode(s, event) {
		t.Fatal("valid request failed")
	}
	first := <-s.events
	if first.Type != "approval.requested" || first.Approval.Path != "README.md" ||
		first.Approval.Before != "original" || first.Approval.After != "updated" {
		t.Fatalf("unexpected approval %+v", first)
	}
	if len(s.events) != 0 || len(s.write) != 0 {
		t.Fatal("duplicate prompt or premature response")
	}
	if err := p.handle(s, action{requestID: "edit-one", decision: drivers.Deny}); err != nil {
		t.Fatal(err)
	}
	expectDecision(t, s, drivers.Deny)
	got, _ := os.ReadFile(file)
	if string(got) != "original" {
		t.Fatal("reject changed the fixture")
	}
	if err := p.handle(s, action{requestID: "edit-one", decision: drivers.Allow}); !errors.Is(err, drivers.ErrRequestGone) {
		t.Fatalf("replay = %v", err)
	}
	if !p.decode(s, editRequest(t, "edit-two", file)) ||
		p.handle(s, action{requestID: "edit-two", decision: drivers.Allow}) != nil {
		t.Fatal("fresh allow failed")
	}
	expectDecision(t, s, drivers.Allow)
}

func TestApprovalUsesPortablePathForNestedFile(t *testing.T) {
	s, _, _ := fixture(t)
	relative := filepath.Join("docs", "README.md")
	absolute := filepath.Join(s.directory, relative)
	if err := os.Mkdir(filepath.Dir(absolute), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(absolute, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{relative, absolute} {
		approval, ok := reviewableApproval(s.directory, editRequest(t, "nested", path))
		if !ok || approval.Path != "docs/README.md" {
			t.Errorf("approval for %q = %+v, valid = %v", path, approval, ok)
		}
	}
}

func TestEditExpiresAndUnsafeInputsAreDenied(t *testing.T) {
	s, p, file := fixture(t)
	s.approvalTTL = -time.Second
	if !p.decode(s, editRequest(t, "expired", file)) {
		t.Fatal("request failed")
	}
	if err := p.handle(s, action{requestID: "expired", decision: drivers.Allow}); !errors.Is(err, drivers.ErrRequestGone) {
		t.Fatalf("expired = %v", err)
	}
	expectDecision(t, s, drivers.Deny)
	if !p.decode(s, editRequest(t, "outside", filepath.Join("..", "sibling"))) {
		t.Fatal("deny should preserve the session")
	}
	expectDecision(t, s, drivers.Deny)
	s.edit = false
	if p.decode(s, editRequest(t, "unexpected", file)) {
		t.Fatal("read-only profile accepted a tool request")
	}
	if len(s.write) > 0 {
		t.Fatal("unexpected decision was sent")
	}
}

func TestDefaultDriverIsConversationOnly(t *testing.T) {
	c := New("claude").Capabilities()
	if !c.Chat || !c.Usage || c.Approvals || c.Diff || c.Quota || c.Resume {
		t.Fatalf("capabilities = %+v", c)
	}
}

func TestStartedProcessCanRespondAndUnexpectedExitClosesSession(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("POSIX subprocess fixture")
	}
	dir := t.TempDir()
	cli := filepath.Join(dir, "claude")
	script := `#!/bin/sh
IFS= read -r init || exit 5
IFS= read -r prompt || exit 9
case "$prompt" in
  *'"role":"user"'*'"type":"user"'*) ;;
  *) exit 9 ;;
esac
printf '%s\n' '{"type":"assistant","message":{"content":[{"type":"text","text":"Hola"}]}}' '{"type":"result","subtype":"success","usage":{"output_tokens":2}}'
exit 7
`
	if err := os.WriteFile(cli, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s, err := New(cli).Start(ctx, drivers.SessionSpec{Directory: dir})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := s.Send(ctx, drivers.Message{Text: "hola"}); err != nil {
		t.Fatal(err)
	}
	var types []string
	for event := range s.Events() {
		types = append(types, event.Type)
		if event.Type == "usage.reported" && (event.Usage.OutputTokens == nil || *event.Usage.OutputTokens != 2 || event.Usage.InputTokens != nil) {
			t.Fatal("usage must preserve missing values")
		}
	}
	want := "user.message,turn.started,assistant.completed,usage.reported,turn.completed,turn.failed,session.failed"
	if strings.Join(types, ",") != want {
		t.Fatalf("events = %v", types)
	}
}

func TestFixtureOnlyWritesFollowingAnExplicitAllow(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("POSIX subprocess fixture")
	}
	dir := t.TempDir()
	cli := filepath.Join(dir, "claude")
	script := `#!/bin/sh
IFS= read -r init || exit 5
IFS= read -r prompt || exit 6
printf '%s\n' '{"type":"control_request","request_id":"change","request":{"subtype":"can_use_tool","tool_name":"Write","input":{"file_path":"created.txt","content":"approved"}}}'
IFS= read -r decision || exit 7
case "$decision" in
  *'"behavior":"allow"'*'"updatedInput"'*) printf approved > created.txt ;;
  *'"behavior":"deny"'*) ;;
  *) exit 8 ;;
esac
printf '%s\n' '{"type":"result","subtype":"success"}'
`
	if err := os.WriteFile(cli, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	for _, decision := range []drivers.Decision{drivers.Deny, drivers.Allow} {
		t.Run(string(decision), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			s, err := (Driver{binary: cli, edit: true}).Start(ctx, drivers.SessionSpec{Directory: dir})
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err := s.Send(ctx, drivers.Message{Text: "fixture"}); err != nil {
				t.Fatal(err)
			}
			authorized := false
			for event := range s.Events() {
				if event.Type == "approval.requested" {
					authorized = true
					if err := s.Decide(ctx, event.Approval.ID, decision); err != nil {
						t.Fatal(err)
					}
				}
			}
			actual, err := os.ReadFile(filepath.Join(dir, "created.txt"))
			if !authorized || (decision == drivers.Deny && !os.IsNotExist(err)) ||
				(decision == drivers.Allow && (err != nil || string(actual) != "approved")) {
				t.Fatalf("unsafe fixture outcome: prompted=%v file=%q err=%v", authorized, actual, err)
			}
		})
	}
}

func TestNoticeWithTextContentDoesNotBreakTheProtocol(t *testing.T) {
	var event wireEvent
	line := `{"type":"user","message":{"role":"user","content":"<local-command-stdout>Set model to opus</local-command-stdout>"}}`
	if err := json.Unmarshal([]byte(line), &event); err != nil || event.Type != "user" {
		t.Fatalf("a text notice must decode, got %v / %+v", err, event)
	}
	s, state, _ := fixture(t)
	state.turn = false
	if !state.decode(s, event) {
		t.Fatal("the notice closed the conversation")
	}
}

func TestAssistantToolAndThinkingPartsBecomeEventsWithBoundedText(t *testing.T) {
	s := &conversation{events: make(chan drivers.Event, 8), cancel: func() {}}
	p := protocolState{seen: map[string]bool{}, turn: true}
	var e wireEvent
	raw := `{"type":"assistant","message":{"content":[{"type":"thinking","thinking":"secreto"},{"type":"tool_use","name":"Read","input":{"file_path":"a.txt","other":"x"}}]}}`
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		t.Fatal(err)
	}
	if !p.decode(s, e) {
		t.Fatal("decode stopped")
	}
	think, tool := <-s.events, <-s.events
	if think.Type != "thinking" || think.Text != "secreto" || tool.Type != "tool.used" || tool.Text != "Read" || tool.Reason != "a.txt" {
		t.Fatalf("events = %+v %+v", think, tool)
	}
}

func TestResultUsageCarriesCacheTokensWhenTheCLISendsThem(t *testing.T) {
	s := &conversation{events: make(chan drivers.Event, 8), cancel: func() {}}
	p := protocolState{seen: map[string]bool{}, turn: true}
	var e wireEvent
	if err := json.Unmarshal([]byte(`{"type":"result","subtype":"success","usage":{"input_tokens":3,"output_tokens":4,"cache_read_input_tokens":100}}`), &e); err != nil {
		t.Fatal(err)
	}
	p.decode(s, e)
	usage := (<-s.events).Usage
	if usage == nil || usage.CachedInputTokens == nil || *usage.CachedInputTokens != 100 || usage.CacheWriteInputTokens != nil {
		t.Fatalf("usage = %+v", usage)
	}
}

func TestInitializeReplyLetsTheFirstMessageBeACommand(t *testing.T) {
	s := &conversation{events: make(chan drivers.Event, 8), cancel: func() {}}
	if s.allowedSlash("/active-orchestrator init") {
		t.Fatal("before the CLI reports its commands a slash message must be refused")
	}
	p := protocolState{seen: map[string]bool{}}
	var e wireEvent
	raw := `{"type":"control_response","response":{"subtype":"success","request_id":"` + catalogRequestID + `","response":{"commands":[{"name":"active-orchestrator"},{"name":"bad name"}]}}}`
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		t.Fatal(err)
	}
	if !p.decode(s, e) {
		t.Fatal("decode stopped")
	}
	if got := <-s.events; got.Type != "session.commands" || got.Catalog == nil || len(got.Catalog.Commands) != 1 {
		t.Fatalf("event = %+v", got)
	}
	if !s.allowedSlash("/active-orchestrator init") || s.allowedSlash("/made-up") {
		t.Fatal("only the reported commands may be sent")
	}
}

func TestInitializeReplyKeepsBoundedDescriptions(t *testing.T) {
	s := &conversation{events: make(chan drivers.Event, 8), cancel: func() {}}
	p := protocolState{seen: map[string]bool{}}
	long := strings.Repeat("é", 300)
	raw, _ := json.Marshal(map[string]any{"type": "control_response", "response": map[string]any{"subtype": "success", "request_id": catalogRequestID,
		"response": map[string]any{"commands": []map[string]string{{"name": "compact", "description": "Resume\nla charla\x00", "argumentHint": "[foco]"}, {"name": "largo", "description": long}}}}})
	var e wireEvent
	if err := json.Unmarshal(raw, &e); err != nil {
		t.Fatal(err)
	}
	p.decode(s, e)
	got := (<-s.events).Catalog
	if got.Descriptions["compact"] != "Resume la charla" || got.Hints["compact"] != "[foco]" {
		t.Fatalf("catalog = %+v", got)
	}
	if d := got.Descriptions["largo"]; len(d) > maxDescription || !utf8.ValidString(d) || !strings.HasSuffix(d, "…") {
		t.Fatalf("long description = %q", d)
	}
}

func TestFirstCommandWaitsForTheCatalogInsteadOfBeingRefused(t *testing.T) {
	s := &conversation{catalogReady: make(chan struct{}), ctx: context.Background()}
	go func() {
		time.Sleep(50 * time.Millisecond)
		s.learnNames([]string{"active-orchestrator"}, nil)
	}()
	s.awaitCatalog(context.Background(), "/active-orchestrator init")
	if !s.allowedSlash("/active-orchestrator init") {
		t.Fatal("the message was judged before the catalog arrived")
	}
	// A plain message never waits.
	plain := &conversation{catalogReady: make(chan struct{}), ctx: context.Background()}
	start := time.Now()
	plain.awaitCatalog(context.Background(), "hola")
	if time.Since(start) > time.Second {
		t.Fatal("a plain message must not wait")
	}
}

func decodeLine(t *testing.T, s *conversation, p *protocolState, raw string) {
	t.Helper()
	var e wireEvent
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		t.Fatal(err)
	}
	if !p.decode(s, e) {
		t.Fatalf("decode stopped on %s", raw)
	}
}

func TestStreamedTextBecomesSnapshotsThatCompletedTextReplaces(t *testing.T) {
	s := &conversation{events: make(chan drivers.Event, 16), cancel: func() {}}
	p := protocolState{seen: map[string]bool{}, turn: true}
	decodeLine(t, s, &p, `{"type":"stream_event","event":{"type":"message_start","message":{"id":"msg_1"}}}`)
	decodeLine(t, s, &p, `{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Ho"}}}`)
	decodeLine(t, s, &p, `{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"la"}}}`)
	decodeLine(t, s, &p, `{"type":"stream_event","event":{"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","text":"x"}}}`)
	decodeLine(t, s, &p, `{"type":"assistant","message":{"id":"msg_1","content":[{"type":"text","text":"Hola"}]}}`)
	var got []drivers.Event
	for len(s.events) > 0 {
		got = append(got, <-s.events)
	}
	last := got[len(got)-1]
	if got[0].Type != "assistant.delta" || got[0].ID != "msg_1#0" || got[0].Text == "" || last.Type != "assistant.completed" || last.ID != "msg_1#0" {
		t.Fatalf("events = %+v", got)
	}
	for _, e := range got[:len(got)-1] {
		if e.Type != "assistant.delta" || e.Text != "Hola" && e.Text != "Ho" {
			t.Fatalf("unexpected %+v", e)
		}
	}
}

func TestFullChannelDropsDeltasWithoutEndingTheSession(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &conversation{ctx: ctx, cancel: cancel, events: make(chan drivers.Event, 4)}
	p := protocolState{seen: map[string]bool{}, turn: true}
	for range 4 {
		s.events <- drivers.Event{Type: "tool.used"}
	}
	decodeLine(t, s, &p, `{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"x"}}}`)
	if ctx.Err() != nil {
		t.Fatal("a delta ended the session")
	}
}

func TestToolResultCarriesBoundedOutputAndSubagentParent(t *testing.T) {
	s := &conversation{events: make(chan drivers.Event, 8), cancel: func() {}}
	p := protocolState{seen: map[string]bool{}, turn: true}
	decodeLine(t, s, &p, `{"type":"assistant","parent_tool_use_id":"toolu_p","message":{"id":"m","content":[{"type":"tool_use","id":"toolu_1","name":"Bash","input":{"command":"ls -la"}}]}}`)
	big := strings.Repeat("a", maxToolOutput+10)
	decodeLine(t, s, &p, `{"type":"user","parent_tool_use_id":"toolu_p","message":{"content":[{"type":"tool_result","tool_use_id":"toolu_1","content":"`+big+`"}]}}`)
	decodeLine(t, s, &p, `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"toolu_2","is_error":true,"content":[{"type":"text","text":"boom"}]}]}}`)
	used, big1, small := <-s.events, <-s.events, <-s.events
	if used.ID != "toolu_1" || used.Detail != "ls -la" || used.Parent != "toolu_p" {
		t.Fatalf("used = %+v", used)
	}
	if big1.Type != "tool.result" || big1.ID != "toolu_1" || len(big1.Output) != maxToolOutput || !big1.Truncated || big1.Parent != "toolu_p" {
		t.Fatalf("big = %d %v", len(big1.Output), big1.Truncated)
	}
	if small.Output != "boom" || small.Truncated || !small.Failed {
		t.Fatalf("small = %+v", small)
	}
}

func TestToolResultImagesAreStoredAside(t *testing.T) {
	s := &conversation{events: make(chan drivers.Event, 8), cancel: func() {}}
	p := protocolState{seen: map[string]bool{}, turn: true}
	png := base64.StdEncoding.EncodeToString([]byte("\x89PNG\r\n\x1a\n" + strings.Repeat("x", 20)))
	html := base64.StdEncoding.EncodeToString([]byte("<script>alert(1)</script>"))
	line := `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":[` +
		`{"type":"image","source":{"type":"base64","media_type":"image/png","data":"` + png + `"}},` +
		`{"type":"image","source":{"type":"base64","media_type":"image/png","data":"` + html + `"}},` +
		`{"type":"image","source":{"type":"base64","media_type":"image/svg+xml","data":"` + png + `"}},` +
		`{"type":"image","source":{"type":"url","media_type":"image/png","data":"` + png + `"}}]}]}}`
	decodeLine(t, s, &p, line)
	ev := <-s.events
	if len(ev.Images) != 1 || ev.Images[0].Mime != "image/png" {
		t.Fatalf("images = %+v", ev.Images)
	}
	data, mime, ok := s.Media(ev.Images[0].ID)
	if !ok || mime != "image/png" || len(data) != 28 {
		t.Fatalf("media = %d %q %v", len(data), mime, ok)
	}
	if _, _, ok := s.Media("nope"); ok {
		t.Fatal("unknown id served")
	}
}

func TestMediaStoreEvictsOldest(t *testing.T) {
	var m mediaStore
	first, _ := m.add("image/png", []byte("a"))
	for i := 0; i < maxMediaEntries; i++ {
		m.add("image/png", []byte("b"))
	}
	if len(m.items) != maxMediaEntries {
		t.Fatalf("items = %d", len(m.items))
	}
	for _, it := range m.items {
		if it.id == first {
			t.Fatal("oldest kept")
		}
	}
}

func TestPictureOverOneMiBSurvivesTheReaderAndIsServed(t *testing.T) {
	// A valid 2 MiB picture is ~2.8 MiB of base64: the old 1 MiB line limit dropped it.
	pic := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 2<<20)...)
	line := `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":[` +
		`{"type":"image","source":{"type":"base64","media_type":"image/png","data":"` + base64.StdEncoding.EncodeToString(pic) + `"}}]}]}}` + "\n"
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &conversation{ctx: ctx, cancel: cancel, events: make(chan drivers.Event, 8), output: make(chan wireEvent)}
	go s.read(io.NopCloser(strings.NewReader(line)))
	wire, ok := <-s.output
	if !ok || wire.Type != "user" {
		t.Fatalf("the line was dropped: %+v", wire)
	}
	p := protocolState{seen: map[string]bool{}, turn: true}
	if !p.decode(s, wire) {
		t.Fatal("decode stopped")
	}
	ev := <-s.events
	if len(ev.Images) != 1 {
		t.Fatalf("images = %+v", ev.Images)
	}
	if data, mime, ok := s.Media(ev.Images[0].ID); !ok || mime != "image/png" || len(data) != len(pic) {
		t.Fatalf("media = %d %q %v", len(data), mime, ok)
	}
}

func TestQueuedApprovalKeepsTheDriverDeadline(t *testing.T) {
	s, p, file := fixture(t)
	if !p.decode(s, editRequest(t, "edit-one", file)) {
		t.Fatal("decode")
	}
	ev := <-s.events
	if ev.Approval.Deadline.IsZero() || !ev.Approval.Deadline.Equal(p.pending.expires) {
		t.Fatalf("deadline = %v, driver expires = %v", ev.Approval.Deadline, p.pending.expires)
	}
}

func TestOverwriteWriteIsMarked(t *testing.T) {
	s, p, file := fixture(t)
	var event wireEvent
	event.Type, event.RequestID = "control_request", "w1"
	event.Request.Subtype, event.Request.Tool = "can_use_tool", "Write"
	event.Request.Input, _ = json.Marshal(map[string]string{"file_path": file, "content": "all new"})
	if !p.decode(s, event) {
		t.Fatal("decode")
	}
	if a := (<-s.events).Approval; a.Operation != drivers.EditFile || !a.Overwrite || a.Before != "original" {
		t.Fatalf("approval = %+v", a)
	}
}
