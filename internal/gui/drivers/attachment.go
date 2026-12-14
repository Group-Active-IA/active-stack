package drivers

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Limits of one message. Images stay under the size the model providers accept.
// A PDF never travels inside the message: it is uploaded to disk (LocalFile).
const (
	MaxAttachments = 5
	MaxImageBytes  = 15 << 18 // 3.75 MiB
	// MaxAttachmentBytes bounds the images of one message together. Codex sizes
	// its echo of a user message on it.
	MaxAttachmentBytes = 8 << 20
	// MaxPDFTextBytes bounds the text the browser extracted from a PDF.
	MaxPDFTextBytes = 8 << 20
	// MaxMessageFileBytes bounds every inline file of one message together:
	// its images plus the extracted PDF text.
	MaxMessageFileBytes = MaxAttachmentBytes + MaxPDFTextBytes
)

const (
	MediaPNG  = "image/png"
	MediaJPEG = "image/jpeg"
	MediaGIF  = "image/gif"
	MediaWebP = "image/webp"
	MediaPDF  = "application/pdf"
	// MediaPDFText is the plain text the browser extracted from a PDF. It is
	// never taken from the content: the sender flags it explicitly.
	MediaPDFText = "text/plain"
)

// Attachment is one binary file sent with a message.
type Attachment struct {
	Name      string
	MediaType string
	Data      []byte
}

// File is one file as a message receives it. PDFText marks the text the
// browser extracted from a PDF; every other file is typed by its content.
type File struct {
	Name    string
	Data    []byte
	PDFText bool
}

// NewAttachments validates files and takes each media type from the content,
// never from what the sender declares.
func NewAttachments(names []string, contents [][]byte) ([]Attachment, error) {
	if len(names) != len(contents) {
		return nil, ErrInvalid
	}
	files := make([]File, len(names))
	for i := range names {
		files[i] = File{Name: names[i], Data: contents[i]}
	}
	return NewFiles(files)
}

// NewFiles validates files like NewAttachments and also accepts the text
// extracted from a PDF when the sender flags it: valid UTF-8, without NUL
// bytes and within MaxPDFTextBytes.
func NewFiles(files []File) ([]Attachment, error) {
	if len(files) > MaxAttachments {
		return nil, ErrInvalid
	}
	var out []Attachment
	total, images := 0, 0
	for _, file := range files {
		data := file.Data
		media, limit := mediaType(data), MaxImageBytes
		switch {
		case file.PDFText:
			media, limit = MediaPDFText, MaxPDFTextBytes
			if len(data) == 0 || !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
				return nil, ErrInvalid
			}
		case media == MediaPDF:
			// Typed only so the session can refuse it for an agent that does not
			// declare it: Claude Code drops the oldest media past 24 MiB, so a PDF
			// goes by upload (LocalFile) and no longer inside the message.
			limit = MaxImageBytes
		default:
			images += len(data)
		}
		total += len(data)
		name := strings.TrimSpace(file.Name)
		if media == "" || len(data) > limit || total > MaxMessageFileBytes || images > MaxAttachmentBytes ||
			name == "" || len(name) > 200 || !utf8.ValidString(name) || strings.ContainsFunc(name, unicode.IsControl) {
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
