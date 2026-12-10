package session

import (
	"net/http"
	"strconv"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// serveMedia answers GET /api/v1/chat/media?projectId=&chat=&id=. The router has
// already authenticated the request and checked Origin and Host. The type comes
// from the fixed allowlist, never from the agent's text, and the browser is told
// not to sniff it.
func (m *Manager) serveMedia(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	id := q.Get("id")
	if len(id) == 0 || len(id) > 64 {
		writeReply(w, nil, ErrInvalid)
		return
	}
	c, err := m.getChat(q.Get("projectId"), q.Get("chat"))
	if err != nil {
		writeReply(w, nil, err)
		return
	}
	c.mu.Lock()
	session := c.session
	c.mu.Unlock()
	source, ok := session.(drivers.MediaSession)
	if !ok {
		writeReply(w, nil, ErrNotFound)
		return
	}
	data, mime, found := source.Media(id)
	if !found || !drivers.MediaTypes[mime] {
		writeReply(w, nil, ErrNotFound)
		return
	}
	h := w.Header()
	h.Set("Content-Type", mime)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Disposition", "inline")
	h.Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}
