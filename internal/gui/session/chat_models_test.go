package session

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

type codexCatalogFixture struct {
	reads      int
	selections []drivers.ModelSelection
}

type blockingModelCatalog struct {
	codexCatalogFixture
	entered chan struct{}
	release chan struct{}
}

func (f *blockingModelCatalog) ListModels(ctx context.Context) ([]drivers.ModelOption, error) {
	f.entered <- struct{}{}
	select {
	case <-f.release:
		return []drivers.ModelOption{}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (*codexCatalogFixture) Agent() model.Agent { return model.AgentCodex }
func (*codexCatalogFixture) Capabilities() drivers.Capabilities {
	return drivers.Capabilities{Chat: true, Effort: true}
}

func (f *codexCatalogFixture) ListModels(context.Context) ([]drivers.ModelOption, error) {
	f.reads++
	return []drivers.ModelOption{
		{ID: "first", Name: "First", Efforts: []drivers.EffortOption{{ID: "high"}}},
		{ID: "second", Name: "Second", Efforts: []drivers.EffortOption{}},
	}, nil
}

func (f *codexCatalogFixture) Start(ctx context.Context, spec drivers.SessionSpec) (drivers.Session, error) {
	return f.StartWithSelection(ctx, spec, drivers.ModelSelection{})
}

func (f *codexCatalogFixture) StartWithSelection(_ context.Context, _ drivers.SessionSpec, selection drivers.ModelSelection) (drivers.Session, error) {
	f.selections = append(f.selections, selection)
	return &approvalFixture{events: make(chan drivers.Event)}, nil
}

func TestCodexCatalogPreservesDriversEndpointAndDoesNotStartChat(t *testing.T) {
	f := &codexCatalogFixture{}
	m := NewManager(workspaceResolver{t.TempDir()}, nil)
	t.Cleanup(m.Close)
	m.AddDriver(f)

	legacy := httptest.NewRecorder()
	m.ServeChat(legacy, httptest.NewRequest(http.MethodGet, "/api/v1/chat/drivers", nil))
	var caps map[string]drivers.Capabilities
	if err := json.Unmarshal(legacy.Body.Bytes(), &caps); err != nil || !caps["codex"].Effort || f.reads != 0 {
		t.Fatalf("legacy reply = %d %s, catalog calls = %d", legacy.Code, legacy.Body, f.reads)
	}
	reply := httptest.NewRecorder()
	m.ServeChat(reply, httptest.NewRequest(http.MethodGet, "/api/v1/chat/drivers?projectId=project&catalog=codex", nil))
	if reply.Code != http.StatusOK || !strings.Contains(reply.Body.String(), `"models":[{"id":"first"`) ||
		f.reads != 1 || len(f.selections) != 0 {
		t.Fatalf("catalog reply = %d %s, reads = %d, chat starts = %v", reply.Code, reply.Body, f.reads, f.selections)
	}
}

func TestCodexChatSelectionValidatesCurrentPairBeforeCreatingWorktree(t *testing.T) {
	f := &codexCatalogFixture{}
	m := NewManager(workspaceResolver{t.TempDir()}, nil)
	t.Cleanup(m.Close)
	m.AddDriver(f)
	for _, tc := range []struct {
		body string
		want int
	}{
		{`"directoryChoice":"isolated","model":"second","effort":"high"`, http.StatusBadRequest},
		{`"directoryChoice":"isolated","model":"missing"`, http.StatusBadRequest},
		{`"directoryChoice":"isolated","effort":"high"`, http.StatusBadRequest},
		{`"directoryChoice":"current","model":"first","effort":"high"`, http.StatusOK},
		{`"directoryChoice":"current","allowShared":true`, http.StatusOK},
	} {
		reply := httptest.NewRecorder()
		body := `{"projectId":"project","agent":"codex",` + tc.body + `}`
		m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/start", strings.NewReader(body)))
		if reply.Code != tc.want || (tc.want == http.StatusBadRequest && !strings.Contains(reply.Body.String(), `"code":"invalid_model"`)) {
			t.Fatalf("%s: reply = %d %s", tc.body, reply.Code, reply.Body)
		}
	}
	if f.reads != 3 || len(f.selections) != 2 || f.selections[0] != (drivers.ModelSelection{Model: "first", Effort: "high"}) ||
		f.selections[1] != (drivers.ModelSelection{}) {
		t.Fatalf("catalog reads = %d, session options = %v", f.reads, f.selections)
	}
}

func TestCodexCatalogLimitIsSharedByReadAndChatPrevalidation(t *testing.T) {
	f := &blockingModelCatalog{entered: make(chan struct{}, 3), release: make(chan struct{})}
	m := NewManager(workspaceResolver{t.TempDir()}, nil)
	t.Cleanup(m.Close)
	m.AddDriver(f)
	const catalogURL = "/api/v1/chat/drivers?projectId=project&catalog=codex"
	read := func() int {
		reply := httptest.NewRecorder()
		m.ServeChat(reply, httptest.NewRequest(http.MethodGet, catalogURL, nil))
		return reply.Code
	}
	chat := func() int {
		reply := httptest.NewRecorder()
		body := `{"projectId":"project","agent":"codex","directoryChoice":"current","model":"missing"}`
		m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/start", strings.NewReader(body)))
		return reply.Code
	}
	done := make(chan int, 2)
	release := sync.OnceFunc(func() { close(f.release) })
	var inflight sync.WaitGroup
	defer func() {
		release()
		inflight.Wait()
	}()
	inflight.Go(func() { done <- read() })
	<-f.entered
	inflight.Go(func() { done <- chat() })
	<-f.entered

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	reply := httptest.NewRecorder()
	m.ServeChat(reply, httptest.NewRequest(http.MethodGet, catalogURL, nil).WithContext(ctx))
	if reply.Code != http.StatusConflict {
		t.Fatalf("expected full catalog lane to report busy, got %d %s", reply.Code, reply.Body)
	}
	release()
	got := []int{<-done, <-done}
	if !slices.Contains(got, http.StatusOK) || !slices.Contains(got, http.StatusBadRequest) {
		t.Fatalf("released reads = %v", got)
	}
}
