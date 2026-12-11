package session

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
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

func bigAttachmentLine(megabytes int) string {
	return `{"type":"user","message":{"content":[{"type":"text","text":"mirá este PDF"},{"type":"document","source":{"type":"base64","media_type":"application/pdf","data":"` +
		strings.Repeat("QUJD", megabytes<<18) + `"}}]}}`
}

func TestReadTranscriptKeepsTextOfMessagesWithHugeAttachments(t *testing.T) {
	for _, mb := range []int{10, 40} {
		line := bigAttachmentLine(mb)
		if len(line) < mb<<20 {
			t.Fatalf("fixture too small: %d", len(line))
		}
		root := writeTranscript(t, `{"type":"user","message":{"content":"antes"}}`, line,
			`{"type":"assistant","message":{"content":[{"type":"text","text":"leí el PDF"}]}}`)
		view, err := readTranscript(root, transcriptID, 100)
		if err != nil || len(view.Messages) != 3 {
			t.Fatalf("%d MB: view = %+v err=%v", mb, view, err)
		}
		if got := view.Messages[1]; got.Text != "mirá este PDF" || !got.HistoryImage {
			t.Fatalf("%d MB: message = %+v", mb, got)
		}
		if view.Messages[2].Text != "leí el PDF" {
			t.Fatalf("line after the attachment lost: %+v", view.Messages[2])
		}
	}
}

func TestReadBoundedLineNeverBuffersTheWholeLine(t *testing.T) {
	line := bigAttachmentLine(40)
	got, err := readBoundedLine(bufio.NewReaderSize(strings.NewReader(line+"\n"), 64<<10), maxTranscriptLine)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) > 2*maxTranscriptString || cap(got) > 4*maxTranscriptString {
		t.Fatalf("kept %d bytes (cap %d) of a %d byte line", len(got), cap(got), len(line))
	}
	var parsed map[string]any
	if json.Unmarshal(got, &parsed) != nil {
		t.Fatal("the shortened line is not valid JSON")
	}
}

func TestReadBoundedLineCutsStringsOnEscapeBoundaries(t *testing.T) {
	text := strings.Repeat("a", maxTranscriptString-1) + `\u00e9\n` + strings.Repeat(`\"x`, 100)
	line := `{"type":"user","message":{"content":"` + text + `"}}`
	got, err := readBoundedLine(bufio.NewReader(strings.NewReader(line)), maxTranscriptLine)
	if !errors.Is(err, io.EOF) {
		t.Fatalf("err = %v", err)
	}
	if message, ok := transcriptMessage(got); !ok || !strings.HasPrefix(message.Text, "aaaa") {
		t.Fatalf("message = %+v ok=%v (line %d bytes)", message, ok, len(got))
	}
}

func TestReadBoundedLineSkipsLinesWhoseStructureIsTooBig(t *testing.T) {
	huge := strings.Repeat("1,", maxTranscriptLine)
	root := writeTranscript(t, `[`+huge+`1]`, `{"type":"user","message":{"content":"sigue"}}`)
	view, err := readTranscript(root, transcriptID, 10)
	if err != nil || len(view.Messages) != 1 || view.Messages[0].Text != "sigue" {
		t.Fatalf("view = %+v err=%v", view, err)
	}
}
