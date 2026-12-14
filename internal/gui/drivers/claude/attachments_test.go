package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestFilesTravelAsContentBlocks(t *testing.T) {
	files := []drivers.Attachment{{Name: "a.png", MediaType: drivers.MediaPNG, Data: []byte("png")}}
	raw, err := json.Marshal(userContent("mirá", files, nil))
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
	if err := json.Unmarshal(raw, &blocks); err != nil || len(blocks) != 2 {
		t.Fatalf("blocks = %s", raw)
	}
	if blocks[0].Type != "image" || blocks[0].Source.Data != "cG5n" || blocks[1].Text != "mirá" {
		t.Fatalf("blocks = %s", raw)
	}
	shown := shownText("mirá", files, nil)
	if strings.Contains(shown, "cG5n") || !strings.Contains(shown, "a.png") {
		t.Fatalf("shown = %q", shown)
	}
}

func TestUploadedPDFTravelsAsItsPath(t *testing.T) {
	local := []drivers.LocalFile{{Name: `in"forme.pdf`, Path: `C:\x\a.pdf`, TextPath: `C:\x\a.txt`, Pages: 37, Bytes: 26_300_000}}
	raw, err := json.Marshal(userContent("resumilo", nil, local))
	if err != nil {
		t.Fatal(err)
	}
	var blocks []struct{ Type, Text string }
	if err := json.Unmarshal(raw, &blocks); err != nil || len(blocks) != 2 || blocks[0].Type != "text" || blocks[1].Text != "resumilo" {
		t.Fatalf("blocks = %s", raw)
	}
	for _, want := range []string{`"in'forme.pdf"`, "37 pages, 25.1 MB", `C:\x\a.pdf`, "Read tool", "pages parameter", `C:\x\a.txt`, "search the text first"} {
		if !strings.Contains(blocks[0].Text, want) {
			t.Errorf("notice lacks %q: %s", want, blocks[0].Text)
		}
	}
	if strings.Contains(blocks[0].Text, "base64") {
		t.Fatal("the PDF bytes must not travel")
	}
	// Without text or pages the notice says less, and a message may be only files.
	only := userContent("", nil, []drivers.LocalFile{{Name: "b.pdf", Path: "/x/b.pdf", Bytes: 1 << 20}})
	got, _ := json.Marshal(only)
	if strings.Contains(string(got), "full text") || strings.Contains(string(got), "(0 pages") || !strings.Contains(string(got), "(1.0 MB)") {
		t.Fatalf("notice = %s", got)
	}
	// The agent learns each time whether pages can be rendered, so an install in
	// the middle of the chat is not hidden by an earlier failure.
	if !strings.Contains(string(got), "cannot render PDF pages") {
		t.Fatalf("notice without the tools = %s", got)
	}
	ready := localFileNotice(drivers.LocalFile{Name: "c.pdf", Path: "/x/c.pdf", Bytes: 1, PDFTools: "/tools/bin"})
	if !strings.Contains(ready, "pdftoppm is installed in /tools/bin") || !strings.Contains(ready, filepath.Join("/tools/bin", "pdftoppm")) ||
		!strings.Contains(ready, filepath.Join("/x", "page")) || strings.Contains(ready, "cannot") {
		t.Fatalf("notice with the tools = %s", ready)
	}
	if shown := shownText("resumilo", nil, local); !strings.Contains(shown, "📎 in\"forme.pdf (25684 KB)") || strings.Contains(shown, `C:\x`) {
		t.Fatalf("shown = %q", shown)
	}
}

func TestClaudeRefusesAnInlinePDF(t *testing.T) {
	if slices.Contains(New("claude").Capabilities().Attachments, drivers.MediaPDF) {
		t.Fatal("Claude still declares inline PDFs")
	}
}

func TestPDFTextTravelsAsAPlainTextDocument(t *testing.T) {
	files, err := drivers.NewFiles([]drivers.File{{Name: "libro.pdf", Data: []byte("Capítulo 1\nTexto"), PDFText: true}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(userContent("resumilo", files, nil))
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
	if shown := shownText("resumilo", files, nil); strings.Contains(shown, "Capítulo") || !strings.Contains(shown, "libro.pdf (1 KB)") {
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

// The turn must complete when the agent reads an uploaded PDF by its path.
func TestLiveAttachmentTurnCompletes(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_LIVE") != "1" {
		t.Skip("set ACTIVE_STACK_LIVE=1 to run against the real Claude Code")
	}
	dir, err := os.MkdirTemp("", "attach")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	filesDir, err := os.MkdirTemp("", "attach-files")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(filesDir) })
	pdf := append([]byte(minimalPDF), bytes.Repeat([]byte("% relleno\n"), 120_000)...)
	path := filepath.Join(filesDir, "nota.pdf")
	if err := os.WriteFile(path, pdf, 0o600); err != nil {
		t.Fatal(err)
	}
	local := []drivers.LocalFile{{Name: "nota.pdf", Path: path, Bytes: len(pdf)}}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	session, err := NewPermissionVerification("claude").StartWithSelection(ctx, drivers.SessionSpec{Directory: dir, FilesDir: filesDir}, drivers.ModelSelection{Model: "haiku"})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if err := session.Send(ctx, drivers.Message{Text: "Respondé solo la palabra clave del PDF.", Files: local}); err != nil {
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
