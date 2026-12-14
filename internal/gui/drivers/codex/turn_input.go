package codex

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

var imageTypes = []string{drivers.MediaPNG, drivers.MediaJPEG}

// Bound decompression independently of the transport's compressed byte limit.
const maxImagePixels = 16 << 20

func (c *conversation) prepareTurnInput(ctx context.Context, msg drivers.Message) (call, []any, error) {
	if len(msg.Files) != 0 {
		return call{}, nil, drivers.ErrUnsupported
	}
	text := strings.TrimSpace(msg.Text)
	if (text == "" && len(msg.Attachments) == 0) || len(text) > 64<<10 {
		return call{}, nil, drivers.ErrInvalid
	}
	parsed, err := c.parseCall(ctx, text)
	if err != nil {
		return call{}, nil, err
	}
	if parsed.compact && len(msg.Attachments) != 0 {
		return call{}, nil, drivers.ErrInvalid
	}
	images, err := imageInputs(msg.Attachments)
	if err != nil {
		return call{}, nil, err
	}
	input := make([]any, 0, 1+len(parsed.skills)+len(images))
	if parsed.text != "" {
		input = append(input, map[string]any{"type": "text", "text": parsed.text, "text_elements": []string{}})
	}
	for _, skill := range parsed.skills {
		input = append(input, map[string]any{"type": "skill", "name": skill.name, "path": skill.path})
	}
	return parsed, append(input, images...), nil
}

func imageInputs(files []drivers.Attachment) ([]any, error) {
	if len(files) > drivers.MaxAttachments {
		return nil, drivers.ErrInvalid
	}
	names, contents := make([]string, len(files)), make([][]byte, len(files))
	for i, file := range files {
		names[i], contents[i] = file.Name, file.Data
	}
	validated, err := drivers.NewAttachments(names, contents)
	if err != nil {
		return nil, err
	}
	var inputs []any
	for _, file := range validated {
		if file.MediaType != drivers.MediaPNG && file.MediaType != drivers.MediaJPEG {
			return nil, drivers.ErrUnsupported
		}
		config, _, err := image.DecodeConfig(bytes.NewReader(file.Data))
		if err != nil || config.Width <= 0 || config.Height <= 0 || config.Width > maxImagePixels/config.Height {
			return nil, drivers.ErrInvalid
		}
		if _, _, err := image.Decode(bytes.NewReader(file.Data)); err != nil {
			return nil, drivers.ErrInvalid
		}
		url := "data:" + file.MediaType + ";base64," + base64.StdEncoding.EncodeToString(file.Data)
		inputs = append(inputs, map[string]any{"type": "image", "url": url})
	}
	return inputs, nil
}

func shownTurnInput(msg drivers.Message) string {
	lines := make([]string, 0, len(msg.Attachments)+1)
	if strings.TrimSpace(msg.Text) != "" {
		lines = append(lines, msg.Text)
	}
	for _, file := range msg.Attachments {
		lines = append(lines, file.Label())
	}
	return strings.Join(lines, "\n")
}
