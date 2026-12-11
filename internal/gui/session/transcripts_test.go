package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const transcriptID = "7b1de656-e9b1-489e-8066-b3b76db7b0f6"

func writeTranscript(t *testing.T, lines ...string) *os.Root {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, transcriptID+".jsonl"), []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return root
}

func TestReadTranscriptKeepsOnlyConversationText(t *testing.T) {
	root := writeTranscript(t,
		`{"type":"summary","summary":"x"}`,
		`{"type":"user","message":{"role":"user","content":"Hola"}}`,
		`not json`,
		`{"type":"assistant","message":{"content":[{"type":"thinking","thinking":"secreto"},{"type":"tool_use","name":"Read","input":{"file_path":"x"}},{"type":"text","text":"Buenas"}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","content":"datos del archivo"}]}}`,
		`{"type":"user","message":{"content":"<command-name>/model</command-name>"}}`,
	)
	view, err := readTranscript(root, transcriptID, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Messages) != 2 || view.Messages[0] != (TranscriptMessage{Role: "user", Text: "Hola"}) || view.Messages[1] != (TranscriptMessage{Role: "assistant", Text: "Buenas"}) {
		t.Fatalf("messages = %+v", view.Messages)
	}
	for _, m := range view.Messages {
		if strings.Contains(m.Text, "secreto") || strings.Contains(m.Text, "datos del archivo") {
			t.Fatalf("leaked non-conversation content: %+v", m)
		}
	}
}

func TestReadTranscriptRejectsOtherNamesAndCapsRows(t *testing.T) {
	root := writeTranscript(t,
		`{"type":"user","message":{"content":"uno"}}`, `{"type":"user","message":{"content":"dos"}}`)
	if _, err := readTranscript(root, "../secret", 10); err == nil {
		t.Fatal("a path-like id must be rejected")
	}
	view, err := readTranscript(root, transcriptID, 1)
	if err != nil || len(view.Messages) != 1 || !view.Truncated {
		t.Fatalf("view = %+v err=%v", view, err)
	}
}

func TestClaudeProjectSlug(t *testing.T) {
	if got := claudeProjectSlug(`C:\Users\Ana\mi app`); got != "C--Users-Ana-mi-app" {
		t.Fatalf("slug = %q", got)
	}
}
