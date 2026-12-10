package claude

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	maxImageBytes   = 5 << 20  // decoded size of one picture
	maxImagesResult = 4        // pictures kept per tool result
	maxMediaEntries = 32       // pictures held per session
	maxMediaTotal   = 24 << 20 // bytes held per session
	maxImageBase64  = (maxImageBytes + 2) / 3 * 4
)

type mediaEntry struct {
	id   string
	mime string
	data []byte
}

// mediaStore holds tool pictures outside the event buffer, oldest evicted first.
type mediaStore struct {
	mu    sync.Mutex
	items []mediaEntry
	total int
}

func (m *mediaStore) add(mime string, data []byte) (string, bool) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", false
	}
	id := hex.EncodeToString(raw)
	m.mu.Lock()
	defer m.mu.Unlock()
	for len(m.items) > 0 && (len(m.items) >= maxMediaEntries || m.total+len(data) > maxMediaTotal) {
		m.total -= len(m.items[0].data)
		m.items = m.items[1:]
	}
	m.items = append(m.items, mediaEntry{id, mime, data})
	m.total += len(data)
	return id, true
}

// Media implements drivers.MediaSession.
func (s *conversation) Media(id string) ([]byte, string, bool) {
	s.media.mu.Lock()
	defer s.media.mu.Unlock()
	for _, item := range s.media.items {
		if item.id == id {
			return item.data, item.mime, true
		}
	}
	return nil, "", false
}

// keepImages stores the allowed pictures of a tool_result content and returns
// their references. Anything oversized, of another type, not base64 or whose
// bytes do not match the declared type is dropped.
func (s *conversation) keepImages(raw json.RawMessage) []drivers.Image {
	var parts []struct {
		Type   string `json:"type"`
		Source struct {
			Type string `json:"type"`
			Mime string `json:"media_type"`
			Data string `json:"data"`
		} `json:"source"`
	}
	if json.Unmarshal(raw, &parts) != nil {
		return nil
	}
	var out []drivers.Image
	for _, part := range parts {
		if len(out) >= maxImagesResult {
			break
		}
		src := part.Source
		if part.Type != "image" || src.Type != "base64" || !drivers.MediaTypes[src.Mime] || len(src.Data) > maxImageBase64 {
			continue
		}
		data, err := base64.StdEncoding.DecodeString(src.Data)
		if err != nil || len(data) == 0 || len(data) > maxImageBytes || http.DetectContentType(data) != src.Mime {
			continue
		}
		if id, ok := s.media.add(src.Mime, data); ok {
			out = append(out, drivers.Image{ID: id, Mime: src.Mime})
		}
	}
	return out
}
