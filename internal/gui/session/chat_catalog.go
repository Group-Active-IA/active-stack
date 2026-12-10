package session

import (
	"errors"
	"net/http"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func (m *Manager) serveChatCatalog(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	operation := q.Get("kind")
	if operation != "mcp" && operation != "memories" {
		writeReply(w, nil, ErrInvalid)
		return
	}
	c, err := m.getChat(q.Get("projectId"), q.Get("id"))
	if err != nil {
		writeReply(w, nil, err)
		return
	}
	inspected, ok := c.session.(drivers.InspectionSession)
	if !ok {
		writeReply(w, map[string]string{"status": "unsupported"}, nil)
		return
	}
	var result any
	if operation == "mcp" {
		result, err = inspected.MCPInventory()
	} else {
		result, err = inspected.NativeMemory(r.Context())
	}
	switch {
	case errors.Is(err, drivers.ErrUnsupported):
		writeReply(w, map[string]string{"status": "unsupported"}, nil)
	case errors.Is(err, drivers.ErrClosed):
		writeReply(w, nil, ErrNotFound)
	case err != nil:
		writeReply(w, nil, ErrUnavailable)
	default:
		writeReply(w, result, nil)
	}
}
