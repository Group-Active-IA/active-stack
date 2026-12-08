package session

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestChatRecoveryListsProjectSessionsUntilClose(t *testing.T) {
	projects := chatStartProjects{"one": t.TempDir(), "two": t.TempDir()}
	m := NewManager(projects, []Program{{ID: "opencode", Name: "OpenCode"}})
	t.Cleanup(m.Close)
	fixture := &approvalFixture{events: make(chan drivers.Event, 3)}
	m.AddDriver(chatStartDriver(func(context.Context, drivers.SessionSpec) (drivers.Session, error) {
		return fixture, nil
	}))
	started := httptest.NewRecorder()
	m.ServeChat(started, httptest.NewRequest(http.MethodPost, "/api/v1/chat/start",
		strings.NewReader(`{"projectId":"one","agent":"opencode","directoryChoice":"current"}`)))
	var frame chatOutput
	if err := json.Unmarshal(started.Body.Bytes(), &frame); started.Code != http.StatusOK || err != nil {
		t.Fatalf("start response: %d %q (%v)", started.Code, started.Body.String(), err)
	}
	active := chatSession{ID: frame.ID, ProjectID: "one", Agent: "opencode", AgentName: "OpenCode", Running: true}
	if frame.Session == nil || frame.Session.Directory == "" {
		t.Fatalf("start did not return session metadata: %+v", frame.Session)
	}
	active.Directory = frame.Session.Directory
	if *frame.Session != active {
		t.Fatalf("start session = %+v, want %+v", *frame.Session, active)
	}
	list := func(project string) []chatSession {
		t.Helper()
		w := httptest.NewRecorder()
		m.ServeTerminals(w, httptest.NewRequest(http.MethodGet, "/api/v1/sessions?projectId="+project, nil))
		var response struct {
			Sessions     []Session     `json:"sessions"`
			ChatSessions []chatSession `json:"chatSessions"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &response); w.Code != http.StatusOK || err != nil || len(response.Sessions) != 0 || response.ChatSessions == nil {
			t.Fatalf("list response: %d %q (%v)", w.Code, w.Body.String(), err)
		}
		return response.ChatSessions
	}
	if chats := list("one"); len(chats) != 1 || chats[0] != withActivity(active, "idle") {
		t.Fatalf("active list = %+v", chats)
	}
	if chats := list("two"); len(chats) != 0 {
		t.Fatalf("other project's list leaked sessions: %+v", chats)
	}
	fixture.events <- drivers.Event{Type: "user.message", Text: "original message"}
	fixture.events <- drivers.Event{Type: "turn.started"}
	fixture.events <- drivers.Event{Type: "assistant.completed", Text: "original reply"}
	_ = fixture.Close()
	c, err := m.getChat("one", active.ID)
	if err != nil {
		t.Fatal(err)
	}
	waitChatStart(t, c.done)
	active.Running = false
	if chats := list("one"); len(chats) != 1 || chats[0] != active {
		t.Fatalf("exited list = %+v", chats)
	}
	frame, err = c.output(0)
	if err != nil || frame.Busy || len(frame.Events) != 3 || frame.Events[0].Text != "original message" || frame.Events[2].Text != "original reply" {
		t.Fatalf("exited session replay = %+v, %v", frame, err)
	}
	closed := httptest.NewRecorder()
	m.ServeChat(closed, httptest.NewRequest(http.MethodPost, "/api/v1/chat/close",
		strings.NewReader(`{"projectId":"one","id":"`+active.ID+`"}`)))
	if closed.Code != http.StatusNoContent || len(list("one")) != 0 {
		t.Fatalf("explicit close did not remove session: %d %q", closed.Code, closed.Body.String())
	}
}

func TestChatReplaySeparatesPaginationFromRunningAndTurnState(t *testing.T) {
	c := &chat{id: "chat", running: true}
	c.appendEvent(drivers.Event{Type: "turn.started"})
	for range 200 {
		c.appendEvent(drivers.Event{Type: "assistant.completed", Text: "reply"})
	}
	frame, err := c.output(0)
	if err != nil || !frame.Running || !frame.Busy || !frame.HasMore || frame.Dropped || frame.Events[0].Sequence != 1 {
		t.Fatalf("first page = %+v, %v", frame, err)
	}
	c.appendEvent(drivers.Event{Type: "turn.cancelled"})
	c.running = false
	after := frame.Events[len(frame.Events)-1].Sequence
	for after < c.sequence {
		frame, err = c.output(after)
		if err != nil || frame.Running || frame.Busy || frame.Dropped || len(frame.Events) == 0 || frame.Events[0].Sequence != after+1 {
			t.Fatalf("page after %d = %+v, %v", after, frame, err)
		}
		after = frame.Events[len(frame.Events)-1].Sequence
		if frame.HasMore != (after < c.sequence) {
			t.Fatalf("page ending at %d has hasMore=%t, sequence=%d", after, frame.HasMore, c.sequence)
		}
	}
}

func TestChatReplaySignalsWhenMemoryBudgetDropsEarlierEvents(t *testing.T) {
	c := &chat{id: "chat", running: true}
	c.appendEvent(drivers.Event{Type: "turn.started"})
	largeReply := strings.Repeat("a", 1<<20)
	for range 5 {
		c.appendEvent(drivers.Event{Type: "assistant.completed", Text: largeReply})
	}
	frame, err := c.output(0)
	if err != nil || !frame.Dropped || !frame.Busy || len(frame.Events) == 0 || frame.Events[0].Sequence <= 1 {
		t.Fatalf("replay after truncation: err=%v dropped=%t busy=%t events=%d", err, frame.Dropped, frame.Busy, len(frame.Events))
	}
}

func withActivity(s chatSession, activity string) chatSession {
	s.Activity = activity
	return s
}
