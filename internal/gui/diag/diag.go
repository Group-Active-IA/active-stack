// Package diag keeps a small local diagnostic log of protocol problems.
// It records metadata only (when, which agent, what kind): never the content of
// a conversation, a file or a prompt.
package diag

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const maxBytes = 1 << 20

// Entry is one line of the log.
type Entry struct {
	Time  time.Time `json:"time"`
	Agent string    `json:"agent"`
	Kind  string    `json:"kind"`
	Code  string    `json:"code,omitempty"`
}

// Log appends entries to Path and keeps at most one older file (Path + ".1").
type Log struct {
	Path string
	mu   sync.Mutex
}

// Default places the log next to the machine's other Active Stack state.
func Default() *Log {
	home, err := os.UserHomeDir()
	if err != nil {
		return &Log{}
	}
	return &Log{Path: filepath.Join(home, ".active-stack", "gui-diagnostico.log")}
}

// Record never fails the caller: a log that cannot be written is dropped.
func (l *Log) Record(e Entry) {
	if l == nil || l.Path == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if e.Time.IsZero() {
		e.Time = time.Now().UTC()
	}
	line, err := json.Marshal(e)
	if err != nil || os.MkdirAll(filepath.Dir(l.Path), 0o700) != nil {
		return
	}
	if info, err := os.Stat(l.Path); err == nil && info.Size()+int64(len(line)) > maxBytes {
		_ = os.Rename(l.Path, l.Path+".1")
	}
	file, err := os.OpenFile(l.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	_, _ = file.Write(append(line, '\n'))
}
