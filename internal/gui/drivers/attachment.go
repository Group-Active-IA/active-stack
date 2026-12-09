package drivers

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Limits of one message. Images stay under the size the model providers accept.
const (
	MaxAttachments     = 5
	MaxImageBytes      = 15 << 18 // 3.75 MiB
	MaxDocumentBytes   = 6 << 20
	MaxAttachmentBytes = 8 << 20
)

const (
	MediaPNG  = "image/png"
	MediaJPEG = "image/jpeg"
	MediaGIF  = "image/gif"
	MediaWebP = "image/webp"
	MediaPDF  = "application/pdf"
)

// Attachment is one binary file sent with a message.
type Attachment struct {
	Name      string
	MediaType string
	Data      []byte
}

// NewAttachments validates files and takes each media type from the content,
// never from what the sender declares.
func NewAttachments(names []string, contents [][]byte) ([]Attachment, error) {
	if len(names) != len(contents) || len(names) > MaxAttachments {
		return nil, ErrInvalid
	}
	var out []Attachment
	total := 0
	for i, data := range contents {
		media := mediaType(data)
		limit := MaxImageBytes
		if media == MediaPDF {
			limit = MaxDocumentBytes
		}
		total += len(data)
		name := strings.TrimSpace(names[i])
		if media == "" || len(data) > limit || total > MaxAttachmentBytes || name == "" || len(name) > 200 ||
			!utf8.ValidString(name) || strings.ContainsFunc(name, unicode.IsControl) {
			return nil, ErrInvalid
		}
		out = append(out, Attachment{Name: name, MediaType: media, Data: data})
	}
	return out, nil
}

func mediaType(data []byte) string {
	has := func(prefix string) bool { return bytes.HasPrefix(data, []byte(prefix)) }
	switch {
	case has("\x89PNG\r\n\x1a\n"):
		return MediaPNG
	case has("\xff\xd8\xff"):
		return MediaJPEG
	case has("GIF87a"), has("GIF89a"):
		return MediaGIF
	case has("RIFF") && len(data) >= 12 && string(data[8:12]) == "WEBP":
		return MediaWebP
	case has("%PDF-"):
		return MediaPDF
	}
	return ""
}

// Label is how an attachment shows in the conversation: its name and size, never
// its content.
func (a Attachment) Label() string {
	return fmt.Sprintf("📎 %s (%d KB)", a.Name, (len(a.Data)+1023)/1024)
}
