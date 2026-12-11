package claude

import (
	"encoding/base64"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

var attachmentTypes = []string{drivers.MediaPNG, drivers.MediaJPEG, drivers.MediaGIF, drivers.MediaWebP, drivers.MediaPDF, drivers.MediaPDFText}

// userContent is the plain text, or the content blocks the CLI accepts when
// files go along: images and documents first, then the text. The text of a PDF
// travels as a plain-text document, not inside the message.
func userContent(text string, files []drivers.Attachment) any {
	if len(files) == 0 {
		return text
	}
	var blocks []map[string]any
	for _, f := range files {
		if f.MediaType == drivers.MediaPDFText {
			blocks = append(blocks, map[string]any{"type": "document", "title": f.Name, "source": map[string]any{
				"type": "text", "media_type": drivers.MediaPDFText, "data": string(f.Data)}})
			continue
		}
		block := map[string]any{"type": "image", "source": map[string]any{
			"type": "base64", "media_type": f.MediaType, "data": base64.StdEncoding.EncodeToString(f.Data)}}
		if f.MediaType == drivers.MediaPDF {
			block["type"], block["title"] = "document", f.Name
		}
		blocks = append(blocks, block)
	}
	if strings.TrimSpace(text) != "" {
		blocks = append(blocks, map[string]any{"type": "text", "text": text})
	}
	return blocks
}

// shownText is the message as the conversation keeps it.
func shownText(text string, files []drivers.Attachment) string {
	lines := make([]string, 0, len(files)+1)
	if strings.TrimSpace(text) != "" {
		lines = append(lines, text)
	}
	for _, f := range files {
		lines = append(lines, f.Label())
	}
	return strings.Join(lines, "\n")
}
