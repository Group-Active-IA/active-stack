package session

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type catalogFixture struct {
	drivers.Session
	mcpReads, memoryReads int
}

func (c *catalogFixture) MCPInventory() (drivers.MCPInventory, error) {
	c.mcpReads++
	return drivers.MCPInventory{Servers: []drivers.MCPServer{{Name: "fixture", Status: "ready"}}}, nil
}

func (c *catalogFixture) NativeMemory(context.Context) (drivers.NativeMemoryStatus, error) {
	c.memoryReads++
	return drivers.NativeMemoryStatus{}, drivers.ErrUnsupported
}

func TestChatCatalogKeepsProjectScopeAndAcceptsOnlyInspection(t *testing.T) {
	driver := &catalogFixture{}
	manager := &Manager{chats: map[string]*chat{"chat": {id: "chat", project: "project", session: driver}}}
	read := func(query string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/chat/catalog?id=chat&"+query, nil)
		w := httptest.NewRecorder()
		manager.ServeChat(w, r)
		return w
	}
	if got := read("projectId=other&kind=mcp"); got.Code != http.StatusNotFound {
		t.Fatalf("foreign project read catalog: %d", got.Code)
	}
	if got := read("projectId=project&kind=login"); got.Code != http.StatusBadRequest {
		t.Fatalf("unrecognized operation: %d", got.Code)
	}
	if driver.mcpReads != 0 || driver.memoryReads != 0 {
		t.Fatal("rejected request reached the driver")
	}
	if got := read("projectId=project&kind=mcp"); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"name":"fixture"`) {
		t.Fatalf("catalog = %d %s", got.Code, got.Body.String())
	}
	if got := read("projectId=project&kind=memories"); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"status":"unsupported"`) {
		t.Fatalf("memory status = %d %s", got.Code, got.Body.String())
	}
}
