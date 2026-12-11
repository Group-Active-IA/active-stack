package codex

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	savedFixtureID   = "019bc254-04ab-7ffe-9e00-d2d5a63ec1a5"
	foreignFixtureID = "019bc254-04ab-7ffe-9e00-d2d5a63ec1a6"
	otherFixtureID   = "019bc254-04ab-7ffe-9e00-d2d5a63ec1a7"
	testProjectID    = "synthetic-registered-project"
)

func savedConversationFixture(t *testing.T) *conversation {
	t.Helper()
	c := parityFixture()
	c.turn = nil
	c.waiting = make(map[int64]pendingRPC)
	c.savedSource = projectSavedSource(testProjectID)
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c.dir = dir
	t.Cleanup(c.stop)
	return c
}

func replySavedRPC(t *testing.T, c *conversation, method string, params, result any) {
	t.Helper()
	request := nextWireMessage(t, c)
	expected, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	if request.Method != method || string(request.Params) != string(expected) {
		t.Fatalf("expected %s %s, got %s %s", method, expected, request.Method, request.Params)
	}
	reply, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	c.receive(rpcMessage{ID: request.ID, Result: reply})
}

func nativeThreadFixture(id, dir, marker string, ephemeral bool) map[string]any {
	return map[string]any{
		"id": id, "cwd": dir, "threadSource": marker, "ephemeral": ephemeral,
		"gitInfo": map[string]string{"branch": "feature"}, "preview": "synthetic message", "updatedAt": 1730000000,
	}
}

func nativeStartFixture(dir string, thread map[string]any) map[string]any {
	return map[string]any{
		"cwd": dir, "approvalPolicy": "on-request", "approvalsReviewer": "user",
		"sandbox": map[string]any{"type": "readOnly", "networkAccess": false}, "thread": thread,
	}
}

func TestSavedThreadStartRequiresOptIn(t *testing.T) {
	for _, test := range []struct {
		name, marker, wantID string
		persist              bool
	}{
		{name: "ephemeral"},
		{name: "saved", persist: true, marker: projectSavedSource(testProjectID), wantID: savedFixtureID},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := savedConversationFixture(t)
			done := make(chan error, 1)
			go func() {
				done <- c.startThread(t.Context(), drivers.SessionSpec{
					Directory: c.dir, ProjectID: testProjectID, Persist: test.persist,
				}, drivers.ModelSelection{})
			}()
			params := map[string]any{
				"cwd": c.dir, "ephemeral": !test.persist, "approvalPolicy": "on-request", "sandbox": "read-only", "approvalsReviewer": "user",
			}
			if test.persist {
				params["threadSource"] = test.marker
			}
			thread := nativeThreadFixture(savedFixtureID, c.dir, test.marker, !test.persist)
			replySavedRPC(t, c, "thread/start", params, nativeStartFixture(c.dir, thread))
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if got := c.SavedThreadID(); got != test.wantID {
				t.Fatalf("saved ID = %q, want %q", got, test.wantID)
			}
		})
	}
}

func TestResumeSavedThreadValidatesPolicyAndReplaysTextInOrder(t *testing.T) {
	c := savedConversationFixture(t)
	thread := nativeThreadFixture(savedFixtureID, c.dir, c.savedSource, false)
	done := make(chan error, 1)
	go func() {
		done <- c.startThread(t.Context(), drivers.SessionSpec{
			Directory: c.dir, ProjectID: testProjectID, SessionID: savedFixtureID,
		}, drivers.ModelSelection{})
	}()
	replySavedRPC(t, c, "thread/read", map[string]any{"threadId": savedFixtureID, "includeTurns": false}, map[string]any{"thread": thread})
	replySavedRPC(t, c, "thread/resume", map[string]any{
		"cwd": c.dir, "threadId": savedFixtureID, "excludeTurns": true,
		"approvalPolicy": "on-request", "sandbox": "read-only", "approvalsReviewer": "user",
	}, nativeStartFixture(c.dir, thread))
	assistant := map[string]any{"item": map[string]string{"id": "assistant", "type": "agentMessage", "text": "synthetic response"}}
	tool := map[string]any{"item": map[string]string{"id": "tool", "type": "commandExecution", "aggregatedOutput": "not a message"}}
	user := map[string]any{"item": map[string]any{"id": "user", "type": "userMessage", "content": []map[string]string{
		{"type": "text", "text": "synthetic request"}, {"type": "localImage", "path": "/private/attachment.png"},
	}}}
	replySavedRPC(t, c, "thread/items/list", map[string]any{"threadId": savedFixtureID, "limit": 12, "sortDirection": "desc"},
		map[string]any{"data": []any{assistant, tool}, "nextCursor": "older-page"})
	replySavedRPC(t, c, "thread/items/list", map[string]any{
		"threadId": savedFixtureID, "limit": 12, "sortDirection": "desc", "cursor": "older-page",
	}, map[string]any{"data": []any{assistant, user}})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	want := []drivers.Event{
		{ID: "user", Type: "user.message", Text: "synthetic request", History: true, HistoryImage: true},
		{ID: "assistant", Type: "assistant.completed", Text: "synthetic response", History: true},
	}
	if c.SavedThreadID() != savedFixtureID || !reflect.DeepEqual(c.SavedHistory(), want) {
		t.Fatalf("saved ID %q, history %+v", c.SavedThreadID(), c.SavedHistory())
	}
}

func TestResumeDoesNotOverrideForeignOrEphemeralThread(t *testing.T) {
	for _, test := range []struct {
		name      string
		directory bool
		ephemeral bool
		marker    string
	}{
		{"foreign", false, false, projectSavedSource(testProjectID)},
		{"ephemeral", true, true, projectSavedSource(testProjectID)},
		{"external client", true, false, ""},
		{"other project same directory", true, false, projectSavedSource("another-registered-project")},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := savedConversationFixture(t)
			dir := c.dir
			if !test.directory {
				dir = t.TempDir()
			}
			done := make(chan error, 1)
			go func() {
				done <- c.startThread(t.Context(), drivers.SessionSpec{
					Directory: c.dir, ProjectID: testProjectID, SessionID: savedFixtureID,
				}, drivers.ModelSelection{})
			}()
			replySavedRPC(t, c, "thread/read", map[string]any{"threadId": savedFixtureID, "includeTurns": false},
				map[string]any{"thread": nativeThreadFixture(savedFixtureID, dir, test.marker, test.ephemeral)})
			if err := <-done; !errors.Is(err, drivers.ErrSavedThreadNotFound) || len(c.send) != 0 {
				t.Fatalf("attempt to resume a foreign thread: %v", err)
			}
		})
	}
}

func TestResumeRejectsDirectoryThatBecameSymlink(t *testing.T) {
	c := savedConversationFixture(t)
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(c.dir, alias); err != nil {
		t.Skipf("cannot create a symlink: %v", err)
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	session, err := New(binary).Start(t.Context(), drivers.SessionSpec{Directory: alias, ProjectID: testProjectID, SessionID: savedFixtureID})
	if !errors.Is(err, drivers.ErrSavedThreadNotFound) || session != nil {
		t.Fatalf("symlinked resume returned %v %v", session, err)
	}
}

func TestListSavedThreadsVerifiesNativeMetadata(t *testing.T) {
	c := savedConversationFixture(t)
	foreign := t.TempDir()
	type listResult struct {
		page drivers.SavedThreadPage
		err  error
	}
	done := make(chan listResult, 1)
	go func() {
		page, err := c.List(t.Context(), []string{c.dir}, "start")
		done <- listResult{page, err}
	}()
	summary := []any{
		map[string]string{"id": foreignFixtureID, "cwd": foreign},
		map[string]string{"id": savedFixtureID, "cwd": c.dir},
		map[string]string{"id": otherFixtureID, "cwd": c.dir},
	}
	replySavedRPC(t, c, "thread/list", map[string]any{
		"cwd": []string{c.dir}, "sourceKinds": []string{"vscode", "appServer"},
		"limit": 12, "sortKey": "updated_at", "modelProviders": []string{}, "cursor": "start",
	}, map[string]any{"data": summary, "nextCursor": "next"})
	for _, id := range []string{savedFixtureID, otherFixtureID} {
		marker := projectSavedSource(testProjectID)
		if id == otherFixtureID {
			marker = projectSavedSource("another-registered-project")
		}
		replySavedRPC(t, c, "thread/read", map[string]any{"threadId": id, "includeTurns": false},
			map[string]any{"thread": nativeThreadFixture(id, c.dir, marker, false)})
	}
	got := <-done
	if got.err != nil || got.page.Cursor != "next" || len(got.page.Threads) != 1 {
		t.Fatalf("unexpected page: %+v", got)
	}
	thread := got.page.Threads[0]
	if thread.ID != savedFixtureID || thread.Directory != c.dir || thread.Branch != "feature" || thread.Preview != "synthetic message" {
		t.Fatalf("unexpected saved thread: %+v", thread)
	}
}

func TestResumeKeepsRecentMessagesWhenAnOlderHistoryPageFails(t *testing.T) {
	c := savedConversationFixture(t)
	thread := nativeThreadFixture(savedFixtureID, c.dir, c.savedSource, false)
	done := make(chan error, 1)
	go func() {
		done <- c.startThread(t.Context(), drivers.SessionSpec{
			Directory: c.dir, ProjectID: testProjectID, SessionID: savedFixtureID,
		}, drivers.ModelSelection{})
	}()
	replySavedRPC(t, c, "thread/read", map[string]any{"threadId": savedFixtureID, "includeTurns": false}, map[string]any{"thread": thread})
	replySavedRPC(t, c, "thread/resume", map[string]any{
		"cwd": c.dir, "threadId": savedFixtureID, "excludeTurns": true,
		"approvalPolicy": "on-request", "sandbox": "read-only", "approvalsReviewer": "user",
	}, nativeStartFixture(c.dir, thread))
	assistant := map[string]any{"item": map[string]string{"id": "assistant", "type": "agentMessage", "text": "synthetic response"}}
	replySavedRPC(t, c, "thread/items/list", map[string]any{"threadId": savedFixtureID, "limit": 12, "sortDirection": "desc"},
		map[string]any{"data": []any{assistant}, "nextCursor": "older-page"})
	replySavedRPC(t, c, "thread/items/list", map[string]any{
		"threadId": savedFixtureID, "limit": 12, "sortDirection": "desc", "cursor": "older-page",
	}, map[string]any{"data": []any{}, "nextCursor": "older-page"})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	history := c.SavedHistory()
	if c.SavedThreadID() != savedFixtureID || len(history) != 1 || history[0].Text != "synthetic response" {
		t.Fatalf("saved ID %q, history %+v", c.SavedThreadID(), history)
	}
	if event := <-c.events; event.Type != "protocol.warning" || event.Text != "saved_history_incomplete" {
		t.Fatalf("unexpected history warning: %+v", event)
	}
}

func TestLargeHistoryReplyReturnsImageMarkerAndTextOnly(t *testing.T) {
	c := savedConversationFixture(t)
	type result struct {
		page drivers.SavedHistoryPage
		err  error
	}
	done := make(chan result, 1)
	go func() {
		page, err := c.historyPage(t.Context(), savedFixtureID, "")
		done <- result{page, err}
	}()
	request := nextWireMessage(t, c)
	if request.Method != historyItemsMethod {
		t.Fatalf("unexpected RPC %q", request.Method)
	}
	data := []any{
		map[string]any{"item": map[string]string{"type": "commandExecution", "aggregatedOutput": strings.Repeat("x", 3<<20)}},
		map[string]any{"item": map[string]any{"id": "image-msg", "type": "userMessage", "content": []any{
			map[string]string{"type": "image", "url": "data:image/png;base64," + strings.Repeat("a", 2<<20)},
			map[string]string{"type": "localImage", "path": "/private/image.png"},
		}}},
		map[string]any{"item": map[string]string{"id": "reply", "type": "agentMessage", "text": "visible response"}},
	}
	wire, err := json.Marshal(map[string]any{"id": request.ID, "result": map[string]any{"data": data}})
	if err != nil {
		t.Fatal(err)
	}
	c.receiveWireLine(wire, false)
	got := <-done
	want := []drivers.Event{
		{Type: "user.message", ID: "image-msg", History: true, HistoryImage: true},
		{Type: "assistant.completed", ID: "reply", Text: "visible response", History: true},
	}
	if got.err != nil || !reflect.DeepEqual(got.page.Events, want) || len(c.events) != 0 {
		t.Fatalf("large history result: %+v (%v)", got.page, got.err)
	}
	// Once the request is resolved, a large reply with that ID is unrequested.
	c.receiveWireLine(wire, false)
	if len(c.events) != 1 || (<-c.events).Type != "protocol.warning" {
		t.Fatal("unrequested large reply was not rejected")
	}
}

func TestHistoryRetriesOversizedPagesWithTheSameCursor(t *testing.T) {
	c := savedConversationFixture(t)
	type result struct {
		page drivers.SavedHistoryPage
		err  error
	}
	done := make(chan result, 1)
	go func() {
		page, err := c.historyPage(t.Context(), savedFixtureID, "older-cursor")
		done <- result{page, err}
	}()
	media := strings.Repeat("A", 9<<20)
	images := []any{
		map[string]any{"item": map[string]any{"id": "one", "type": "userMessage", "content": []any{map[string]string{
			"type": "image", "url": "data:image/png;base64," + media,
		}}}},
		map[string]any{"item": map[string]any{"id": "two", "type": "userMessage", "content": []any{map[string]string{
			"type": "image", "url": "data:image/png;base64," + media,
		}}}},
	}
	for _, limit := range []int{12, 6, 3, 1} {
		request := nextWireMessage(t, c)
		var params struct {
			Limit            int
			Cursor, ThreadID string
		}
		if request.Method != historyItemsMethod || json.Unmarshal(request.Params, &params) != nil ||
			params.Limit != limit || params.Cursor != "older-cursor" || params.ThreadID != savedFixtureID {
			t.Fatalf("history request at limit %d: %s", limit, request.Params)
		}
		data := images
		if limit == 1 {
			data = images[:1]
		}
		wire, err := json.Marshal(map[string]any{"id": request.ID, "result": map[string]any{
			"data": data, "nextCursor": "continue-from-image",
		}})
		if err != nil {
			t.Fatal(err)
		}
		line, tooLong, err := readCodexWireLine(bufio.NewReaderSize(strings.NewReader(string(wire)+"\n"), 64<<10))
		if err != nil || tooLong != (limit != 1) || (tooLong && len(line) > 4096) {
			t.Fatalf("wire read at limit %d: oversized=%v, retained=%d, %v", limit, tooLong, len(line), err)
		}
		c.receiveWireLine(line, tooLong)
	}
	got := <-done
	want := []drivers.Event{{Type: "user.message", ID: "one", History: true, HistoryImage: true}}
	if got.err != nil || !reflect.DeepEqual(got.page.Events, want) || got.page.Cursor != "continue-from-image" || len(c.events) != 0 {
		t.Fatalf("retried history: %+v (%v)", got.page, got.err)
	}
}
