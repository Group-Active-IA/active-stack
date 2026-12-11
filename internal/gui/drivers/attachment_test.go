package drivers

import (
	"bytes"
	"testing"
)

func TestAttachmentTypeComesFromTheContent(t *testing.T) {
	files, err := NewAttachments([]string{"a.txt", "b.png"}, [][]byte{[]byte("%PDF-1.7 x"), []byte("\x89PNG\r\n\x1a\nx")})
	if err != nil || files[0].MediaType != MediaPDF || files[1].MediaType != MediaPNG {
		t.Fatalf("files = %+v, %v", files, err)
	}
}

func TestAttachmentsAreRefused(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n")
	big := append(bytes.Clone(png), make([]byte, MaxImageBytes)...)
	pdf := append([]byte("%PDF-"), make([]byte, MaxDocumentBytes-5)...)
	tooBigPDF := append(bytes.Clone(pdf), 0)
	image := append(bytes.Clone(png), make([]byte, MaxImageBytes-len(png))...)
	cases := map[string]struct {
		names []string
		data  [][]byte
	}{
		"unknown content":  {[]string{"a.png"}, [][]byte{[]byte("MZ\x90")}},
		"image too large":  {[]string{"a.png"}, [][]byte{big}},
		"pdf too large":    {[]string{"a.pdf"}, [][]byte{tooBigPDF}},
		"total too large":  {[]string{"a.pdf", "b.pdf"}, [][]byte{pdf, pdf}},
		"images too large": {[]string{"a.png", "b.png", "c.png"}, [][]byte{image, image, image}},
		"text by its name": {[]string{"a.txt"}, [][]byte{[]byte("hola")}},
		"control in name":  {[]string{"a\n.png"}, [][]byte{png}},
		"empty name":       {[]string{" "}, [][]byte{png}},
		"too many":         {make([]string, MaxAttachments+1), make([][]byte, MaxAttachments+1)},
		"names do not add": {[]string{"a"}, nil},
	}
	for name, c := range cases {
		if _, err := NewAttachments(c.names, c.data); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestPDFLimitsLeaveRoomForAnImage(t *testing.T) {
	pdf := append([]byte("%PDF-"), make([]byte, MaxDocumentBytes-5)...)
	png := []byte("\x89PNG\r\n\x1a\n")
	image := append(bytes.Clone(png), make([]byte, MaxMessageFileBytes-MaxDocumentBytes-len(png))...)
	if files, err := NewAttachments([]string{"a.pdf", "b.png"}, [][]byte{pdf, image}); err != nil || len(files) != 2 {
		t.Fatalf("files = %d, %v", len(files), err)
	}
	if _, err := NewAttachments([]string{"a.pdf", "b.png"}, [][]byte{pdf, append(image, 0)}); err == nil {
		t.Fatal("a message over the total was accepted")
	}
	// Images keep their own total.
	image = append(bytes.Clone(png), make([]byte, MaxImageBytes-len(png))...)
	if _, err := NewAttachments([]string{"a.png", "b.png"}, [][]byte{image, image}); err != nil {
		t.Fatal(err)
	}
}

func TestPDFTextIsAcceptedOnlyWhenFlagged(t *testing.T) {
	text := []byte("Página 1\nTexto del PDF con tildes: ñ")
	files, err := NewFiles([]File{{Name: "libro.pdf", Data: text, PDFText: true}})
	if err != nil || files[0].MediaType != MediaPDFText || string(files[0].Data) != string(text) || files[0].Name != "libro.pdf" {
		t.Fatalf("files = %+v, %v", files, err)
	}
	if _, err := NewFiles([]File{{Name: "libro.txt", Data: text}}); err == nil {
		t.Fatal("unflagged text was accepted")
	}
	// A flagged PDF keeps the flag's type: the bytes are checked as text.
	pdf, err := NewFiles([]File{{Name: "a.pdf", Data: []byte("%PDF-1.7 x"), PDFText: true}})
	if err != nil || pdf[0].MediaType != MediaPDFText {
		t.Fatalf("pdf = %+v, %v", pdf, err)
	}
	for name, data := range map[string][]byte{
		"empty":     {},
		"nul":       []byte("a\x00b"),
		"not utf-8": {0xff, 0xfe},
		"too large": bytes.Repeat([]byte("a"), MaxPDFTextBytes+1),
	} {
		if _, err := NewFiles([]File{{Name: "a.pdf", Data: data, PDFText: true}}); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if _, err := NewFiles([]File{{Name: "a.pdf", Data: bytes.Repeat([]byte("a"), MaxPDFTextBytes), PDFText: true}}); err != nil {
		t.Fatalf("text at the limit: %v", err)
	}
}
