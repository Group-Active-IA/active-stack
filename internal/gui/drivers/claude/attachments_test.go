package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestFilesTravelAsContentBlocks(t *testing.T) {
	files := []drivers.Attachment{
		{Name: "a.png", MediaType: drivers.MediaPNG, Data: []byte("png")},
		{Name: "n.pdf", MediaType: drivers.MediaPDF, Data: []byte("pdf")},
	}
	raw, err := json.Marshal(userContent("mirá", files))
	if err != nil {
		t.Fatal(err)
	}
	var blocks []struct {
		Type, Title, Text string
		Source            struct {
			Media string `json:"media_type"`
			Data  string
		}
	}
	if err := json.Unmarshal(raw, &blocks); err != nil || len(blocks) != 3 {
		t.Fatalf("blocks = %s", raw)
	}
	if blocks[0].Type != "image" || blocks[0].Source.Data != "cG5n" || blocks[1].Type != "document" ||
		blocks[1].Title != "n.pdf" || blocks[2].Text != "mirá" {
		t.Fatalf("blocks = %s", raw)
	}
	shown := shownText("mirá", files)
	if strings.Contains(shown, "cG5n") || !strings.Contains(shown, "a.png") {
		t.Fatalf("shown = %q", shown)
	}
}

func TestPDFTextTravelsAsAPlainTextDocument(t *testing.T) {
	files, err := drivers.NewFiles([]drivers.File{{Name: "libro.pdf", Data: []byte("Capítulo 1\nTexto"), PDFText: true}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(userContent("resumilo", files))
	if err != nil {
		t.Fatal(err)
	}
	var blocks []map[string]any
	if err := json.Unmarshal(raw, &blocks); err != nil || len(blocks) != 2 {
		t.Fatalf("blocks = %s", raw)
	}
	want := map[string]any{"type": "document", "title": "libro.pdf",
		"source": map[string]any{"type": "text", "media_type": "text/plain", "data": "Capítulo 1\nTexto"}}
	if got, _ := json.Marshal(blocks[0]); string(got) != mustJSON(t, want) || blocks[1]["text"] != "resumilo" {
		t.Fatalf("blocks = %s", raw)
	}
	if shown := shownText("resumilo", files); strings.Contains(shown, "Capítulo") || !strings.Contains(shown, "libro.pdf (1 KB)") {
		t.Fatalf("shown = %q", shown)
	}
	if !slices.Contains(New("claude").Capabilities().Attachments, drivers.MediaPDFText) {
		t.Fatal("Claude does not declare the text of a PDF")
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// The turn must complete with a message far larger than one wire line.
func TestLiveAttachmentTurnCompletes(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_LIVE") != "1" {
		t.Skip("set ACTIVE_STACK_LIVE=1 to run against the real Claude Code")
	}
	dir, err := os.MkdirTemp("", "attach")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	pdf := append([]byte(minimalPDF), bytes.Repeat([]byte("% relleno\n"), 120_000)...)
	files, err := drivers.NewAttachments([]string{"nota.pdf"}, [][]byte{pdf})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	session, err := New("claude").StartWithSelection(ctx, drivers.SessionSpec{Directory: dir}, drivers.ModelSelection{Model: "haiku"})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if err := session.Send(ctx, drivers.Message{Text: "Respondé solo la palabra clave del PDF.", Attachments: files}); err != nil {
		t.Fatal(err)
	}
	var reply strings.Builder
	for {
		select {
		case event, open := <-session.Events():
			if !open {
				t.Fatalf("session ended; reply = %q", reply.String())
			}
			t.Log(event.Type)
			if strings.HasPrefix(event.Type, "assistant") {
				reply.WriteString(event.Text)
			}
			if event.Type == "turn.completed" {
				if !strings.Contains(reply.String(), "MANDARINA") {
					t.Fatalf("reply = %q", reply.String())
				}
				return
			}
		case <-ctx.Done():
			t.Fatal("the turn did not complete")
		}
	}
}

const minimalPDF = "%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n" +
	"3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 300 200]/Contents 4 0 R/Resources<</Font<</F1 5 0 R>>>>>>endobj\n" +
	"4 0 obj<</Length 60>>stream\nBT /F1 18 Tf 20 100 Td (La palabra clave es MANDARINA) Tj ET\nendstream\nendobj\n" +
	"5 0 obj<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>endobj\ntrailer<</Root 1 0 R>>\n"
