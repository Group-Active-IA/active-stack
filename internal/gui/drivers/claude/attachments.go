package claude

import (
	"encoding/base64"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// A PDF is never an inline attachment: it is uploaded to the chat's folder and
// read with the Read tool (see localFileNotice).
var attachmentTypes = []string{drivers.MediaPNG, drivers.MediaJPEG, drivers.MediaGIF, drivers.MediaWebP, drivers.MediaPDFText}

// userContent is the plain text, or the content blocks the CLI accepts when
// files go along: images first, then the text. The text of a PDF travels as a
// plain-text document, not inside the message. Uploaded files become one text
// block each, telling the agent where they are.
func userContent(text string, files []drivers.Attachment, local []drivers.LocalFile) any {
	if len(files) == 0 && len(local) == 0 {
		return text
	}
	var blocks []map[string]any
	for _, f := range files {
		if f.MediaType == drivers.MediaPDFText {
			blocks = append(blocks, map[string]any{"type": "document", "title": f.Name, "source": map[string]any{
				"type": "text", "media_type": drivers.MediaPDFText, "data": string(f.Data)}})
			continue
		}
		blocks = append(blocks, map[string]any{"type": "image", "source": map[string]any{
			"type": "base64", "media_type": f.MediaType, "data": base64.StdEncoding.EncodeToString(f.Data)}})
	}
	for _, f := range local {
		blocks = append(blocks, map[string]any{"type": "text", "text": localFileNotice(f)})
	}
	if strings.TrimSpace(text) != "" {
		blocks = append(blocks, map[string]any{"type": "text", "text": text})
	}
	return blocks
}

// localFileNotice tells the agent where an uploaded PDF is. The paths come from
// the server, never from the browser. The wording stays English: it is an
// instruction to the model, not interface text.
func localFileNotice(f drivers.LocalFile) string {
	facts := f.Size()
	if f.Pages > 0 {
		facts = fmt.Sprintf("%d pages, %s", f.Pages, facts)
	}
	notice := fmt.Sprintf("Attached file %q (%s) is at %s. Read it with the Read tool (use the pages parameter if it has more than 10 pages).",
		drivers.Quote(f.Name), facts, f.Path)
	if f.TextPath != "" {
		notice += fmt.Sprintf(" Its full text is at %s: search the text first and open specific PDF pages as images only when you need them.", f.TextPath)
	}
	if f.PDFTools != "" {
		// Claude Code may keep missing a pdftoppm installed after it started, so
		// the notice names the program and a folder it may write the page to.
		notice += fmt.Sprintf(" PDF pages can be rendered as images: pdftoppm is installed in %s. If the Read tool still says pdftoppm is not installed (this chat started before the install), render the page with Bash, e.g. \"%s\" -f N -l N -png -r 110 \"%s\" \"%s\", and Read the PNG.",
			f.PDFTools, filepath.Join(f.PDFTools, "pdftoppm"), f.Path, filepath.Join(filepath.Dir(f.Path), "page"))
	} else {
		notice += " The Read tool cannot render PDF pages as images right now (pdftoppm is not installed yet): it only gets the text."
	}
	return notice
}

// shownText is the message as the conversation keeps it.
func shownText(text string, files []drivers.Attachment, local []drivers.LocalFile) string {
	lines := make([]string, 0, len(files)+len(local)+1)
	if strings.TrimSpace(text) != "" {
		lines = append(lines, text)
	}
	for _, f := range files {
		lines = append(lines, f.Label())
	}
	for _, f := range local {
		lines = append(lines, f.Label())
	}
	return strings.Join(lines, "\n")
}
