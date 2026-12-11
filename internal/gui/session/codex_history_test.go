package session

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

const codexSavedFixtureID = "019469aa-951a-7112-9d38-9baf1ecf112a"

type codexHistoryFixture struct {
	specs      []drivers.SessionSpec
	threads    map[string]drivers.SavedThread
	history    []drivers.Event
	readIDs    []string
	listedDirs []string
	cursor     string
}

func (*codexHistoryFixture) Agent() model.Agent { return model.AgentCodex }
func (*codexHistoryFixture) Capabilities() drivers.Capabilities {
	return drivers.Capabilities{Chat: true, Resume: true}
}
func (d *codexHistoryFixture) OpenSavedThreads(context.Context, string, string) (drivers.SavedThreads, error) {
	return d, nil
}
func (d *codexHistoryFixture) Start(_ context.Context, spec drivers.SessionSpec) (drivers.Session, error) {
	d.specs = append(d.specs, spec)
	id := spec.SessionID
	if spec.Persist && id == "" {
		id = codexSavedFixtureID
	}
	var history []drivers.Event
	if spec.SessionID != "" {
		history = slices.Clone(d.history)
		slices.Reverse(history)
	}
	return &codexHistorySession{
		claudeSpecSession: claudeSpecSession{events: make(chan drivers.Event)}, id: id, history: history,
	}, nil
}
func (d *codexHistoryFixture) List(_ context.Context, dirs []string, cursor string) (drivers.SavedThreadPage, error) {
	d.listedDirs = slices.Clone(dirs)
	d.cursor = cursor
	page := drivers.SavedThreadPage{Cursor: "next"}
	for _, thread := range d.threads {
		page.Threads = append(page.Threads, thread)
	}
	return page, nil
}
func (d *codexHistoryFixture) Get(_ context.Context, id string) (drivers.SavedThread, error) {
	thread, ok := d.threads[id]
	if !ok {
		return drivers.SavedThread{}, drivers.ErrSavedThreadNotFound
	}
	return thread, nil
}
func (d *codexHistoryFixture) History(_ context.Context, id, _ string) (drivers.SavedHistoryPage, error) {
	d.readIDs = append(d.readIDs, id)
	return drivers.SavedHistoryPage{Events: d.history}, nil
}
func (*codexHistoryFixture) Close() error { return nil }

type codexHistorySession struct {
	claudeSpecSession
	id      string
	history []drivers.Event
}

func (s *codexHistorySession) SavedThreadID() string         { return s.id }
func (s *codexHistorySession) SavedHistory() []drivers.Event { return s.history }

func postCodexChat(m *Manager, options string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	input := `{"projectId":"p","agent":"codex","directoryChoice":"current"` + options + `}`
	m.ServeChat(w, httptest.NewRequest(http.MethodPost, "/api/v1/chat/start", strings.NewReader(input)))
	return w
}

func TestCodexSavingIsOptIn(t *testing.T) {
	m := NewManager(chatStartProjects{"p": t.TempDir()}, nil)
	t.Cleanup(m.Close)
	d := &codexHistoryFixture{}
	m.AddDriver(d)

	private := postCodexChat(m, "")
	if private.Code != http.StatusOK || d.specs[0].Persist ||
		strings.Contains(private.Body.String(), "agentSessionId") || strings.Contains(private.Body.String(), "persisted") {
		t.Fatalf("unexpected private chat: %d %s", private.Code, private.Body.String())
	}
	saved := postCodexChat(m, `,"allowShared":true,"persist":true`)
	if saved.Code != http.StatusOK || !d.specs[1].Persist || !strings.Contains(saved.Body.String(), codexSavedFixtureID) {
		t.Fatalf("unexpected saved chat: %d %s", saved.Code, saved.Body.String())
	}
}

func TestCodexResumeScopesDirectoryAndRestoresHistory(t *testing.T) {
	policy, repo := worktreeFixture(t)
	tree, err := policy.create(repo, strings.Repeat("88", 16))
	if err != nil {
		t.Fatal(err)
	}
	worktree, err := filepath.EvalSymlinks(tree.path)
	if err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	repo, err = filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(chatStartProjects{"p": repo}, nil)
	m.workspacePolicy = policy
	t.Cleanup(m.Close)
	d := &codexHistoryFixture{
		threads: map[string]drivers.SavedThread{
			codexSavedFixtureID: {ID: codexSavedFixtureID, Directory: worktree, Branch: tree.branch},
			"foreign":           {ID: "foreign", Directory: other},
		},
		history: []drivers.Event{
			{Type: "assistant.completed", Text: "respuesta", History: true},
			{Type: "user.message", Text: "pregunta", History: true},
		},
	}
	m.AddDriver(d)

	for _, id := range []string{"foreign", "ephemeral"} {
		w := postCodexChat(m, `,"resumeId":"`+id+`"`)
		if w.Code != http.StatusNotFound || len(d.specs) != 0 {
			t.Fatalf("foreign or missing thread reached driver: %d %s", w.Code, w.Body.String())
		}
	}
	w := postCodexChat(m, `,"resumeId":"`+codexSavedFixtureID+`"`)
	var got chatOutput
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &got) != nil ||
		got.Session == nil || !got.Session.Isolated || got.Session.Directory != worktree || !got.Persisted ||
		got.AgentSessionID != codexSavedFixtureID || len(d.specs) != 1 || d.specs[0].Directory != worktree ||
		d.specs[0].SessionID != codexSavedFixtureID || !d.specs[0].Persist {
		t.Fatalf("resume: %d %s", w.Code, w.Body.String())
	}
	if len(got.Events) != 2 || got.Events[0].Text != "pregunta" || got.Events[1].Text != "respuesta" || !got.Events[1].History {
		t.Fatalf("wrong history sequence: %+v", got.Events)
	}
	c, err := m.getChat("p", got.ID)
	if err != nil {
		t.Fatal(err)
	}
	page, err := c.output(got.Events[1].Sequence)
	if err != nil || len(page.Events) != 0 {
		t.Fatalf("history replayed after cursor: %+v %v", page.Events, err)
	}
	w = postCodexChat(m, `,"allowShared":true,"resumeId":"`+codexSavedFixtureID+`"`)
	if w.Code != http.StatusConflict || len(d.specs) != 1 {
		t.Fatalf("duplicate live thread: %d %s", w.Code, w.Body.String())
	}

	if err := m.haltChat(c); err != nil {
		t.Fatal(err)
	}
	runFixtureGit(t, repo, "worktree", "remove", worktree)
	w = postCodexChat(m, `,"resumeId":"`+codexSavedFixtureID+`"`)
	if w.Code != http.StatusNotFound || len(d.specs) != 1 {
		t.Fatalf("removed worktree: %d %s", w.Code, w.Body.String())
	}
}

func TestCodexTranscriptEndpointsFilterTheProject(t *testing.T) {
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(chatStartProjects{"p": repo}, nil)
	m.workspacePolicy.home = t.TempDir()
	t.Cleanup(m.Close)
	d := &codexHistoryFixture{
		threads: map[string]drivers.SavedThread{
			codexSavedFixtureID: {ID: codexSavedFixtureID, Directory: repo, Branch: "main", Preview: "visible"},
			"foreign":           {ID: "foreign", Directory: t.TempDir(), Preview: "private"},
		},
		history: []drivers.Event{
			{Type: "assistant.completed", Text: "visible"},
			{Type: "tool.used", Text: "hidden"},
			{Type: "user.message", Text: "question"},
		},
	}
	m.AddDriver(d)
	request := func(suffix string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		m.ServeChat(w, httptest.NewRequest(http.MethodGet, "/api/v1/chat/transcripts?projectId=p&agent=codex"+suffix, nil))
		return w
	}
	list := request("&cursor=previous")
	if list.Code != http.StatusOK || strings.Contains(list.Body.String(), `"preview":"private"`) || !strings.Contains(list.Body.String(), `"nextCursor":"next"`) ||
		!slices.Equal(d.listedDirs, []string{repo}) || d.cursor != "previous" {
		t.Fatalf("list: %d %s", list.Code, list.Body.String())
	}
	view := request("&id=foreign")
	if view.Code != http.StatusNotFound || len(d.readIDs) != 0 {
		t.Fatalf("foreign history was read: %d %s", view.Code, view.Body.String())
	}
	view = request("&id=" + codexSavedFixtureID)
	var transcript TranscriptView
	if view.Code != http.StatusOK || json.Unmarshal(view.Body.Bytes(), &transcript) != nil ||
		len(transcript.Messages) != 2 || transcript.Messages[0].Text != "question" || strings.Contains(view.Body.String(), "hidden") {
		t.Fatalf("view: %d %s", view.Code, view.Body.String())
	}
	if entries, err := os.ReadDir(m.workspacePolicy.home); err != nil || len(entries) != 0 {
		t.Fatalf("history reads should leave the GUI home untouched: %v %v", entries, err)
	}
}
