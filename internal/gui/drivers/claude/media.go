package claude

import (
	"encoding/base64"
	"encoding/json"
	"net/http"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	maxImageBytes   = 5 << 20 // decoded size of one picture
	maxImagesResult = 4       // pictures kept per tool result
	maxImageBase64  = (maxImageBytes + 2) / 3 * 4
)

// Media implements drivers.MediaSession.
func (s *conversation) Media(id string) ([]byte, string, bool) {
	return s.media.Media(id)
}

// keepImages stores the allowed pictures of a tool_result content and returns
// their references. Anything oversized, of another type, not base64 or whose
// bytes do not match the declared type is dropped.
func (s *conversation) keepImages(raw json.RawMessage) []drivers.Image {
	var parts []struct {
		Type   string `json:"type"`
		Source struct {
			Type string `json:"type"`
			Mime string `json:"media_type"`
			Data string `json:"data"`
		} `json:"source"`
	}
	if json.Unmarshal(raw, &parts) != nil {
		return nil
	}
	var out []drivers.Image
	for _, part := range parts {
		if len(out) >= maxImagesResult {
			break
		}
		src := part.Source
		if part.Type != "image" || src.Type != "base64" || !drivers.MediaTypes[src.Mime] || len(src.Data) > maxImageBase64 {
			continue
		}
		data, err := base64.StdEncoding.DecodeString(src.Data)
		if err != nil || len(data) == 0 || len(data) > maxImageBytes || http.DetectContentType(data) != src.Mime {
			continue
		}
		if id, ok := s.media.Add(src.Mime, data); ok {
			out = append(out, drivers.Image{ID: id, Mime: src.Mime})
		}
	}
	return out
}
