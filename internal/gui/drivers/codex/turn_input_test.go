package codex

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"slices"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func fixtureImage(t *testing.T, name string, encode func(*bytes.Buffer, image.Image) error) drivers.Attachment {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, 8, 8))
	picture.Set(1, 1, color.RGBA{255, 0, 0, 255})
	var wire bytes.Buffer
	if err := encode(&wire, picture); err != nil {
		t.Fatal(err)
	}
	return drivers.Attachment{Name: name, Data: wire.Bytes()}
}

func TestPrepareTurnInputEncodesOnlyValidatedImages(t *testing.T) {
	c := parityFixture()
	t.Cleanup(c.stop)
	pngFile := fixtureImage(t, "figuras.png", func(w *bytes.Buffer, im image.Image) error { return png.Encode(w, im) })
	jpegFile := fixtureImage(t, "captura.jpeg", func(w *bytes.Buffer, im image.Image) error { return jpeg.Encode(w, im, nil) })
	msg := drivers.Message{Text: " mirá las figuras ", Attachments: []drivers.Attachment{pngFile, jpegFile}}
	_, input, err := c.prepareTurnInput(t.Context(), msg)
	if err != nil || len(input) != 3 {
		t.Fatalf("expected text followed by two images, got %d: %v", len(input), err)
	}
	if input[0].(map[string]any)["text"] != "mirá las figuras" {
		t.Fatalf("unexpected text item: %#v", input[0])
	}
	for i, mediaType := range []string{drivers.MediaPNG, drivers.MediaJPEG} {
		img := input[i+1].(map[string]any)
		want := "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(msg.Attachments[i].Data)
		if img["type"] != "image" || img["url"] != want {
			t.Fatalf("image %d does not map to its native inline input", i)
		}
	}
	if shown := shownTurnInput(msg); !strings.Contains(shown, "figuras.png") || strings.Contains(shown, "base64") {
		t.Fatalf("display must use attachment labels, got %q", shown)
	}
	_, input, err = c.prepareTurnInput(t.Context(), drivers.Message{Attachments: []drivers.Attachment{pngFile}})
	if err != nil || len(input) != 1 || input[0].(map[string]any)["type"] != "image" {
		t.Fatalf("image-only message must be valid: %v", err)
	}
	if !slices.Equal(New("").Capabilities().Attachments, []string{drivers.MediaPNG, drivers.MediaJPEG}) {
		t.Fatal("Codex must advertise the formats sent as image input")
	}
}

func TestPrepareTurnInputRefusesCorruptOverLimitAndUnsupportedFiles(t *testing.T) {
	c := parityFixture()
	t.Cleanup(c.stop)
	large := make([]byte, drivers.MaxImageBytes+1)
	copy(large, "\x89PNG\r\n\x1a\n")
	for _, test := range []struct {
		file drivers.Attachment
		err  error
	}{
		{drivers.Attachment{Name: "corrupt.png", Data: []byte("\x89PNG\r\n\x1a\nremains")}, drivers.ErrInvalid},
		{drivers.Attachment{Name: "large.png", Data: large}, drivers.ErrInvalid},
		{drivers.Attachment{Name: "raw.pdf", Data: []byte("%PDF-1.7")}, drivers.ErrUnsupported},
	} {
		_, _, err := c.prepareTurnInput(t.Context(), drivers.Message{Text: "draft", Attachments: []drivers.Attachment{test.file}})
		if !errors.Is(err, test.err) {
			t.Fatalf("%s: expected %v, got %v", test.file.Name, test.err, err)
		}
	}
}

// Codex cannot read an uploaded PDF by path: the panel starts it with
// "--disable shell_tool" and declines every item/commandExecution/requestApproval,
// so it has no tool that opens a file or runs pdftoppm. Declaring LocalFiles
// would only let the server accept uploads the agent can never read. This test
// pins that decision; revisit it together with driver.go startConnection.
func TestCodexRefusesLocalFilesBecauseItCannotReadByPath(t *testing.T) {
	if (Driver{}).Capabilities().LocalFiles {
		t.Fatal("Codex declares LocalFiles but the panel gives it no tool to read files by path")
	}
	c := parityFixture()
	file := drivers.LocalFile{Name: "a.pdf", Path: "/x/a.pdf", Bytes: 10}
	for name, msg := range map[string]drivers.Message{
		"files only": {Files: []drivers.LocalFile{file}},
		"text+files": {Text: "resumí", Files: []drivers.LocalFile{file}},
	} {
		if _, input, err := c.prepareTurnInput(t.Context(), msg); !errors.Is(err, drivers.ErrUnsupported) || input != nil {
			t.Fatalf("%s: err=%v input=%v, want ErrUnsupported", name, err, input)
		}
	}
}
