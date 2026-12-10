package drivers

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

const (
	maxMediaEntries = 32
	maxMediaTotal   = 24 << 20
)

type mediaEntry struct {
	id   string
	mime string
	data []byte
}

// ImageStore holds tool pictures outside the event buffer, oldest evicted first.
type ImageStore struct {
	mu    sync.Mutex
	items []mediaEntry
	total int
}

// Add retains owned image bytes and returns an opaque ID. Callers validate the image first.
func (m *ImageStore) Add(mime string, data []byte) (string, bool) {
	if len(data) > maxMediaTotal {
		return "", false
	}
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", false
	}
	id := hex.EncodeToString(raw)
	m.mu.Lock()
	defer m.mu.Unlock()
	for len(m.items) > 0 && (len(m.items) >= maxMediaEntries || m.total+len(data) > maxMediaTotal) {
		m.total -= len(m.items[0].data)
		m.items[0] = mediaEntry{}
		m.items = m.items[1:]
	}
	m.items = append(m.items, mediaEntry{id, mime, data})
	m.total += len(data)
	return id, true
}

// Media returns the immutable bytes of a stored image.
func (m *ImageStore) Media(id string) ([]byte, string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, item := range m.items {
		if item.id == id {
			return item.data, item.mime, true
		}
	}
	return nil, "", false
}
