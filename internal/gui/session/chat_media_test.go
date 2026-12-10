package session

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type mediaFixture struct{ approvalFixture }

func (f *mediaFixture) Media(id string) ([]byte, string, bool) {
	switch id {
	case "ok":
		return []byte("\x89PNG\r\n\x1a\n"), "image/png", true
	case "bad":
		return []byte("<script>"), "text/html", true
	}
	return nil, "", false
}

func TestServeMediaFixedTypeAndNoSniff(t *testing.T) {
	m := NewManager(nil, nil)
	c := &chat{id: "chat", project: "project", running: true, session: &mediaFixture{}, cancel: func() {}, done: make(chan struct{})}
	m.chats[c.id] = c
	get := func(query string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		m.ServeChat(w, httptest.NewRequest(http.MethodGet, "/api/v1/chat/media?"+query, nil))
		return w
	}
	w := get("projectId=project&chat=chat&id=ok")
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("ok: %d %v", w.Code, w.Header())
	}
	for _, q := range []string{"projectId=project&chat=chat&id=bad", "projectId=project&chat=chat&id=nope", "projectId=other&chat=chat&id=ok", "projectId=project&chat=chat"} {
		if code := get(q).Code; code == 200 {
			t.Errorf("%s served", q)
		}
	}
	c.session = &approvalFixture{events: make(chan drivers.Event)}
	if get("projectId=project&chat=chat&id=ok").Code == 200 {
		t.Error("session without media served")
	}
}
