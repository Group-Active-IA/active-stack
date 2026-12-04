package session

import (
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"
)

const maxRulesBytes = 64 << 10

// ChatRules reports whether the project's CLAUDE.md reaches the agent. The chat
// process does not load settings, so the GUI reads the file itself and passes it
// as an appended system prompt.
type ChatRules struct {
	File      string `json:"file"`
	Present   bool   `json:"present"`
	Bytes     int    `json:"bytes,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

// prepareChatRules reads CLAUDE.md from the session directory with a size cap
// and writes it to a private temporary file. The caller removes dir when the
// chat ends. A missing or unreadable file leaves the chat without project rules.
func prepareChatRules(directory string) (file, dir string, info *ChatRules) {
	info = &ChatRules{File: "CLAUDE.md"}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return "", "", info
	}
	defer root.Close()
	stat, err := root.Lstat("CLAUDE.md")
	if err != nil || !stat.Mode().IsRegular() {
		return "", "", info
	}
	f, err := root.Open("CLAUDE.md")
	if err != nil {
		return "", "", info
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxRulesBytes+1))
	if err != nil || len(data) == 0 {
		return "", "", info
	}
	if len(data) > maxRulesBytes {
		data = data[:maxRulesBytes]
		for len(data) > 0 && !utf8.Valid(data) {
			data = data[:len(data)-1]
		}
		info.Truncated = true
	}
	dir, err = os.MkdirTemp("", "active-stack-rules-")
	if err != nil {
		return "", "", info
	}
	path := filepath.Join(dir, "CLAUDE.md")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		_ = os.RemoveAll(dir)
		return "", "", info
	}
	info.Present, info.Bytes = true, len(data)
	return path, dir, info
}
