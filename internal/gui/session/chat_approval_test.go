package session

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type approvalFixture struct {
	events         chan drivers.Event
	decided        chan drivers.Decision
	path           string
	close          sync.Once
	beforeDecision func()
}

func (f *approvalFixture) Events() <-chan drivers.Event                { return f.events }
func (f *approvalFixture) Send(context.Context, drivers.Message) error { return nil }
func (f *approvalFixture) Interrupt(context.Context) error             { return f.Close() }
func (f *approvalFixture) Close() error {
	f.close.Do(func() { close(f.events) })
	return nil
}
func (f *approvalFixture) Decide(ctx context.Context, _ string, decision drivers.Decision) error {
	if f.beforeDecision != nil {
		f.beforeDecision()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if decision == drivers.Allow {
		if err := os.WriteFile(f.path, []byte("new\n"), 0600); err != nil {
			return err
		}
	}
	f.decided <- decision
	return nil
}

func newApprovalFixture(t *testing.T, ttl time.Duration, capable bool) (*Manager, *chat, *approvalFixture) {
	t.Helper()
	dir := t.TempDir()
	fixture := &approvalFixture{events: make(chan drivers.Event, 16), decided: make(chan drivers.Decision, 8), path: filepath.Join(dir, "README.md")}
	if err := os.WriteFile(fixture.path, []byte("old\n"), 0600); err != nil {
		t.Fatal(err)
	}
	m := NewManager(nil, nil)
	c := &chat{id: "chat", project: "project", directory: dir, running: true, session: fixture, cancel: func() {},
		capabilities: drivers.Capabilities{Approvals: capable, Diff: capable}, approvalTTL: ttl,
		approvalsSeen: make(map[string]struct{}), done: make(chan struct{})}
	m.chats[c.id] = c
	go m.watchChat(c, nil)
	t.Cleanup(m.Close)
	return m, c, fixture
}

func makeRequest(id string) drivers.Event {
	return drivers.Event{Type: "approval.requested", Approval: &drivers.Approval{
		ID: id, Path: "README.md", Tool: "fixture", Operation: drivers.EditFile, Before: "old", After: "new",
	}}
}

func waitForApproval(t *testing.T, c *chat, id string) {
	t.Helper()
	end := time.Now().Add(2 * time.Second)
	for time.Now().Before(end) {
		frame, err := c.output(0)
		if err == nil && frame.Pending != nil && frame.Pending.ID == id {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("approval %s did not appear", id)
}

func fixtureDecision(t *testing.T, f *approvalFixture, want drivers.Decision) {
	t.Helper()
	select {
	case decision := <-f.decided:
		if decision != want {
			t.Fatalf("driver decision = %q, want %q", decision, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("missing driver decision %q", want)
	}
}

func assertFile(t *testing.T, f *approvalFixture, want string) {
	t.Helper()
	data, err := os.ReadFile(f.path)
	if string(data) != want || err != nil {
		t.Fatalf("file = %q, want %q, err = %v", data, want, err)
	}
}

func TestChatApprovalRejectsAndConsumesRepeatedEvent(t *testing.T) {
	m, c, f := newApprovalFixture(t, time.Minute, true)
	f.events <- makeRequest("1")
	waitForApproval(t, c, "1")

	post := func(project, action string) int {
		t.Helper()
		body, err := json.Marshal(chatInput{Project: project, ID: c.id, RequestID: "1", Decision: drivers.Decision(action)})
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(http.MethodPost, "/api/v1/chat/decision", bytes.NewReader(body))
		w := httptest.NewRecorder()
		m.ServeChat(w, r)
		return w.Code
	}
	if got := post("different", "allow"); got != http.StatusNotFound {
		t.Fatalf("cross-project request got %d", got)
	}
	if got := post("project", "always"); got != http.StatusBadRequest {
		t.Fatalf("invalid action got %d", got)
	}
	if got := post("project", "deny"); got != http.StatusNoContent {
		t.Fatalf("deny got %d", got)
	}
	fixtureDecision(t, f, drivers.Deny)
	f.events <- makeRequest("1")
	f.events <- makeRequest("2")
	waitForApproval(t, c, "2")
	if got := post("project", "allow"); got != http.StatusConflict {
		t.Fatalf("repeated allow got %d", got)
	}
	assertFile(t, f, "old\n")
	select {
	case decision := <-f.decided:
		t.Fatalf("unexpected driver decision %q", decision)
	default:
	}
}

func TestChatApprovalConcurrentRequestsAllowOnce(t *testing.T) {
	_, c, f := newApprovalFixture(t, time.Minute, true)
	f.events <- makeRequest("1")
	waitForApproval(t, c, "1")
	errs := make(chan error, 2)
	for range 2 {
		go func() { errs <- c.decide(context.Background(), "1", drivers.Allow) }()
	}
	first, second := <-errs, <-errs
	if (first != nil || !errors.Is(second, drivers.ErrRequestGone)) && (second != nil || !errors.Is(first, drivers.ErrRequestGone)) {
		t.Fatalf("duplicate outcomes: %v, %v", first, second)
	}
	fixtureDecision(t, f, drivers.Allow)
	assertFile(t, f, "new\n")
}

func TestChatApprovalDisconnectPreservesOrDeliversDecision(t *testing.T) {
	_, c, f := newApprovalFixture(t, time.Minute, true)
	f.events <- makeRequest("1")
	waitForApproval(t, c, "1")
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.decide(cancelled, "1", drivers.Allow); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled before consumption: %v", err)
	}
	waitForApproval(t, c, "1")

	request, disconnect := context.WithCancel(context.Background())
	defer disconnect()
	f.beforeDecision = disconnect
	if err := c.decide(request, "1", drivers.Deny); err != nil {
		t.Fatalf("disconnect during delivery: %v", err)
	}
	fixtureDecision(t, f, drivers.Deny)
	assertFile(t, f, "old\n")
	if err := c.decide(context.Background(), "1", drivers.Allow); !errors.Is(err, drivers.ErrRequestGone) {
		t.Fatalf("replayed decision: %v", err)
	}
}

func TestChatApprovalExpiresAndReportsClosure(t *testing.T) {
	t.Run("expired", func(t *testing.T) {
		_, c, f := newApprovalFixture(t, 60*time.Millisecond, true)
		f.events <- makeRequest("1")
		fixtureDecision(t, f, drivers.Deny)
		if err := c.decide(context.Background(), "1", drivers.Allow); !errors.Is(err, drivers.ErrRequestGone) {
			t.Fatal(err)
		}
		frame, err := c.output(0)
		if err != nil || frame.Pending != nil || frame.Events[len(frame.Events)-1].Reason != "expired" {
			t.Fatalf("frame: %+v, %v", frame, err)
		}
		assertFile(t, f, "old\n")
	})

	t.Run("process closed", func(t *testing.T) {
		_, c, f := newApprovalFixture(t, time.Minute, true)
		f.events <- makeRequest("1")
		waitForApproval(t, c, "1")
		_ = f.Close()
		select {
		case <-c.done:
		case <-time.After(2 * time.Second):
			t.Fatal("close was not observed")
		}
		if err := c.decide(context.Background(), "1", drivers.Allow); !errors.Is(err, drivers.ErrClosed) {
			t.Fatal(err)
		}
		frame, err := c.output(0)
		if err != nil || frame.Pending != nil || frame.Running || frame.Events[len(frame.Events)-1].Reason != "closed" {
			t.Fatalf("frame: %+v, %v", frame, err)
		}
		assertFile(t, f, "old\n")
	})
}

func TestChatApprovalRejectsOutOfScopeAndStaleDiff(t *testing.T) {
	_, c, f := newApprovalFixture(t, time.Minute, true)
	for _, path := range []string{"../outside", ".git/config", "/README.md", "a/../README.md", ".env", "missing/README.md"} {
		event := makeRequest("invalid")
		event.Approval.Path = path
		if validateApproval(c.directory, *event.Approval) {
			t.Errorf("ineligible path accepted: %s", path)
		}
	}
	f.events <- makeRequest("1")
	waitForApproval(t, c, "1")
	if err := os.WriteFile(f.path, []byte("updated by another process\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := c.decide(context.Background(), "1", drivers.Allow); !errors.Is(err, drivers.ErrRequestGone) {
		t.Fatal(err)
	}
	fixtureDecision(t, f, drivers.Deny)
	assertFile(t, f, "updated by another process\n")
}

func TestChatApprovalWithUnavailableCapability(t *testing.T) {
	_, c, f := newApprovalFixture(t, time.Minute, false)
	f.events <- makeRequest("1")
	fixtureDecision(t, f, drivers.Deny)
	frame, err := c.output(0)
	if err != nil || frame.Pending != nil {
		t.Fatalf("frame: %+v, %v", frame, err)
	}
	if err := c.decide(context.Background(), "1", drivers.Allow); !errors.Is(err, drivers.ErrUnsupported) {
		t.Fatal(err)
	}
	assertFile(t, f, "old\n")
}
