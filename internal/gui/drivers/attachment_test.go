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
	half := append([]byte("%PDF-"), make([]byte, MaxDocumentBytes-5)...)
	cases := map[string]struct {
		names []string
		data  [][]byte
	}{
		"unknown content":  {[]string{"a.png"}, [][]byte{[]byte("MZ\x90")}},
		"image too large":  {[]string{"a.png"}, [][]byte{big}},
		"total too large":  {[]string{"a.pdf", "b.pdf"}, [][]byte{half, half}},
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
