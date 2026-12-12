package session

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Read-only view of the conversations Claude keeps on disk for a project.
// Nothing is written, links are not followed (os.Root) and only text of the
// person and the agent is returned: no tool inputs, results or reasoning.
const (
	maxTranscripts     = 50
	maxTranscriptLines = 4000
	maxTranscriptText  = 8 << 10
	maxTranscriptRows  = 500
	// A line is never held whole: readBoundedLine keeps at most maxTranscriptLine
	// bytes of structure and cuts each string to maxTranscriptString, so a message
	// that carried a large PDF (a line of tens of MB) costs a few KiB of memory.
	maxTranscriptLine   = 4 << 20
	maxTranscriptString = 32 << 10
)

type TranscriptInfo struct {
	ID        string    `json:"id"`
	Modified  time.Time `json:"modified"`
	Preview   string    `json:"preview,omitempty"`
	Directory string    `json:"directory,omitempty"`
	Branch    string    `json:"branch,omitempty"`
}

type TranscriptMessage struct {
	Role         string `json:"role"`
	Text         string `json:"text"`
	HistoryImage bool   `json:"historyImage,omitempty"`
}

type TranscriptView struct {
	ID         string              `json:"id"`
	Messages   []TranscriptMessage `json:"messages"`
	Truncated  bool                `json:"truncated,omitempty"`
	NextCursor string              `json:"nextCursor,omitempty"`
}

// systemReminder is a block the CLI adds around what the person wrote; it is
// never part of the conversation shown.
var systemReminder = regexp.MustCompile(`(?s)<system-reminder>.*?(?:</system-reminder>|$)`)

var nonPathChars = regexp.MustCompile(`[^A-Za-z0-9]`)

// claudeProjectSlug mirrors how Claude names the folder for a working directory.
func claudeProjectSlug(dir string) string { return nonPathChars.ReplaceAllString(dir, "-") }

func openTranscriptRoot(dir string) (*os.Root, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return os.OpenRoot(filepath.Join(home, ".claude", "projects", claudeProjectSlug(dir)))
}

func listTranscripts(dir string) []TranscriptInfo {
	root, err := openTranscriptRoot(dir)
	if err != nil {
		return []TranscriptInfo{}
	}
	defer root.Close()
	entries, err := fsReadDir(root)
	if err != nil {
		return []TranscriptInfo{}
	}
	out := []TranscriptInfo{}
	for _, entry := range entries {
		id, isJSONL := strings.CutSuffix(entry.Name(), ".jsonl")
		if !isJSONL || !agentSessionPattern.MatchString(id) || !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		out = append(out, TranscriptInfo{ID: id, Modified: info.ModTime().UTC()})
	}
	slices.SortFunc(out, func(a, b TranscriptInfo) int { return b.Modified.Compare(a.Modified) })
	if len(out) > maxTranscripts {
		out = out[:maxTranscripts]
	}
	for i := range out {
		if view, err := readTranscript(root, out[i].ID, 1); err == nil && len(view.Messages) > 0 {
			out[i].Preview = clipText(view.Messages[0].Text, 120)
		}
	}
	return out
}

func fsReadDir(root *os.Root) ([]os.DirEntry, error) {
	dir, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	return dir.ReadDir(-1)
}

func clipText(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	if len(text) <= limit {
		return text
	}
	return strings.ToValidUTF8(text[:limit], "") + "…"
}

func readTranscript(root *os.Root, id string, limit int) (TranscriptView, error) {
	if !agentSessionPattern.MatchString(id) {
		return TranscriptView{}, ErrInvalid
	}
	file, err := root.Open(id + ".jsonl")
	if err != nil {
		return TranscriptView{}, ErrNotFound
	}
	defer file.Close()
	view := TranscriptView{ID: id, Messages: []TranscriptMessage{}}
	reader := bufio.NewReaderSize(file, 64<<10)
	for lines := 0; lines < maxTranscriptLines; lines++ {
		line, err := readBoundedLine(reader, maxTranscriptLine)
		if len(line) > 0 {
			if message, ok := transcriptMessage(line); ok {
				if len(view.Messages) >= limit {
					view.Truncated = true
					break
				}
				view.Messages = append(view.Messages, message)
			}
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				return view, err
			}
			return view, nil
		}
	}
	return view, nil
}

// readBoundedLine returns one JSON line with every string value cut to
// maxTranscriptString bytes. The base64 of a document or image block is the
// only thing that makes a line huge, and it is dropped while reading, never
// accumulated. It returns nil when the structure itself exceeds limit.
func readBoundedLine(r *bufio.Reader, limit int) ([]byte, error) {
	var out []byte
	overflow := false
	inString, escaped, dropping := false, false, false
	kept, unicodeLeft := 0, 0
	emit := func(c byte) {
		if overflow {
			return
		}
		if len(out) >= limit {
			overflow, out = true, nil
			return
		}
		out = append(out, c)
	}
	for {
		c, err := r.ReadByte()
		if err != nil {
			if overflow {
				out = nil
			}
			return out, err
		}
		if c == '\n' {
			if overflow {
				return nil, nil
			}
			return out, nil
		}
		if !inString {
			if c == '"' {
				inString, escaped, dropping, kept, unicodeLeft = true, false, false, 0, 0
			}
			emit(c)
			continue
		}
		switch {
		case escaped:
			escaped = false
			if c == 'u' {
				unicodeLeft = 4
			}
			if !dropping {
				emit(c)
			}
		case unicodeLeft > 0:
			unicodeLeft--
			if !dropping {
				emit(c)
			}
		case c == '\\':
			escaped = true
			// Past the cap only at a boundary: an escape is never cut in half.
			if !dropping && kept >= maxTranscriptString {
				dropping = true
			}
			if !dropping {
				emit(c)
				kept++
			}
		case c == '"':
			inString = false
			emit(c)
		default:
			if !dropping && kept >= maxTranscriptString {
				dropping = true
			}
			if !dropping {
				emit(c)
				kept++
			}
		}
	}
}

func transcriptMessage(line []byte) (TranscriptMessage, bool) {
	var entry struct {
		Type    string `json:"type"`
		Message struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &entry) != nil || (entry.Type != "user" && entry.Type != "assistant") {
		return TranscriptMessage{}, false
	}
	var text string
	attachment := false
	if json.Unmarshal(entry.Message.Content, &text) == nil {
		text = systemReminder.ReplaceAllString(text, "")
	} else {
		var parts []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
		if json.Unmarshal(entry.Message.Content, &parts) != nil {
			return TranscriptMessage{}, false
		}
		var texts []string
		for _, part := range parts {
			if part.Type == "image" || part.Type == "document" {
				attachment = true // its bytes were dropped while reading the line
			}
			if part.Type == "text" && part.Text != "" {
				if shown := strings.TrimSpace(systemReminder.ReplaceAllString(part.Text, "")); shown != "" {
					texts = append(texts, shown)
				}
			}
		}
		text = strings.Join(texts, "\n")
	}
	text = strings.TrimSpace(text)
	if (text == "" && !attachment) || strings.HasPrefix(text, "<") {
		return TranscriptMessage{}, false // the CLI's own notices, not conversation
	}
	if len(text) > maxTranscriptText {
		text = strings.ToValidUTF8(text[:maxTranscriptText], "") + "…"
	}
	return TranscriptMessage{Role: entry.Type, Text: text, HistoryImage: attachment}, true
}

// ServeTranscripts lists the project's saved Claude conversations or reads one.
func (m *Manager) ServeTranscripts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	root, err := m.resolver.OpenProject(q.Get("projectId"))
	if err != nil {
		writeReply(w, nil, ErrNotFound)
		return
	}
	defer root.Close()
	switch q.Get("agent") {
	case codexAgentID:
		m.serveCodexTranscripts(w, r, root)
		return
	case "", "claude":
	default:
		writeReply(w, nil, ErrInvalid)
		return
	}
	dir := root.Name()
	if id := q.Get("id"); id != "" {
		transcripts, err := openTranscriptRoot(dir)
		if err != nil {
			writeReply(w, nil, ErrNotFound)
			return
		}
		defer transcripts.Close()
		view, err := readTranscript(transcripts, id, maxTranscriptRows)
		writeReply(w, view, err)
		return
	}
	writeReply(w, map[string]any{"transcripts": listTranscripts(dir)}, nil)
}
