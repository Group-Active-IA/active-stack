package codex

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"net/url"
	"path"
	"strings"
	"unicode"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	maxArtifactImage  = 512 << 10 // Leave room for the JSON envelope in the wire limit.
	maxArtifactPixels = 16 << 20
	maxArtifactText   = 16 << 10
	maxArtifacts      = 4
)

// Artifact events share the tool ID for the active turn and are never fetched
// using a path or URL named by the agent.
func artifactToolID(n notification) string {
	switch n.Item.Type {
	case "mcpToolCall", "dynamicToolCall", "imageView", "imageGeneration":
		if n.Item.ID != "" && len(n.Item.ID) <= 128 && len(n.TurnID) <= 128 {
			return "artifact:" + n.TurnID + ":" + n.Item.ID
		}
	}
	return ""
}

func (c *conversation) Media(id string) ([]byte, string, bool) {
	return c.media.Media(id)
}

func (c *conversation) publishArtifacts(n notification) {
	id := artifactToolID(n)
	if id == "" || c.turn == nil || c.turn.interrupting {
		return
	}
	result := drivers.Event{Type: "tool.result", ID: id}
	switch n.Item.Type {
	case "imageView":
		result.ArtifactUnavailable = true
	case "imageGeneration":
		var data string
		if n.Item.FileID != nil || json.Unmarshal(n.Item.Result, &data) != nil || data == "" {
			result.ArtifactUnavailable = true
		} else {
			c.addArtifactImage(&result, "", data)
		}
	case "mcpToolCall":
		var tool struct{ Content []artifactContent }
		if json.Unmarshal(n.Item.Result, &tool) == nil {
			c.addArtifactContent(&result, tool.Content)
		}
		result.ArtifactUnavailable = result.ArtifactUnavailable || n.Item.MCPAppUI != nil || n.Item.MCPAppResourceURI != ""
	case "dynamicToolCall":
		c.addArtifactContent(&result, n.Item.ContentItems)
	}
	if result.ArtifactUnavailable || len(result.Images) != 0 || len(result.TextArtifacts) != 0 {
		c.emit(result)
	}
}

type artifactContent struct {
	Type     string
	Data     string
	MimeType string
	ImageURL string
	Resource struct {
		URI      string
		MimeType string
		Text     *string
		Blob     string
	}
}

func (c *conversation) addArtifactContent(ev *drivers.Event, content []artifactContent) {
	for _, part := range content {
		if len(ev.Images)+len(ev.TextArtifacts) >= maxArtifacts {
			ev.ArtifactUnavailable = true
			return
		}
		switch part.Type {
		case "image":
			c.addArtifactImage(ev, part.MimeType, part.Data)
		case "inputImage":
			if strings.HasPrefix(part.ImageURL, "data:") {
				c.addArtifactImage(ev, "", part.ImageURL)
			} else {
				ev.ArtifactUnavailable = true
			}
		case "resource_link":
			ev.ArtifactUnavailable = true
		case "resource":
			res := part.Resource
			name, allowed := artifactName(res.URI, res.MimeType)
			if !allowed {
				ev.ArtifactUnavailable = true
				continue
			}
			switch {
			case res.Blob != "" && drivers.MediaTypes[res.MimeType]:
				c.addArtifactImage(ev, res.MimeType, res.Blob)
			case res.Text != nil && len(*res.Text) <= maxArtifactText && textArtifactSuffix(res.MimeType) != "":
				ev.TextArtifacts = append(ev.TextArtifacts, drivers.TextArtifact{Name: name, Text: *res.Text})
			default:
				ev.ArtifactUnavailable = true
			}
		}
	}
}

func (c *conversation) addArtifactImage(ev *drivers.Event, mime, source string) {
	if strings.HasPrefix(source, "data:") {
		header, body, ok := strings.Cut(source[len("data:"):], ",")
		resultMIME, encoded := strings.CutSuffix(header, ";base64")
		if !ok || !encoded || !drivers.MediaTypes[resultMIME] || (mime != "" && mime != resultMIME) {
			ev.ArtifactUnavailable = true
			return
		}
		mime, source = resultMIME, body
	}
	if len(source) == 0 || len(source) > base64.StdEncoding.EncodedLen(maxArtifactImage) {
		ev.ArtifactUnavailable = true
		return
	}
	data, err := base64.StdEncoding.Strict().DecodeString(source)
	detected := http.DetectContentType(data)
	if err != nil || len(data) > maxArtifactImage ||
		(detected != drivers.MediaPNG && detected != drivers.MediaJPEG && detected != drivers.MediaGIF) ||
		(mime != "" && mime != detected) {
		ev.ArtifactUnavailable = true
		return
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 || config.Width > maxArtifactPixels/config.Height {
		ev.ArtifactUnavailable = true
		return
	}
	id, ok := c.media.Add(detected, data)
	if !ok {
		ev.ArtifactUnavailable = true
		return
	}
	ev.Images = append(ev.Images, drivers.Image{ID: id, Mime: detected})
}

func textArtifactSuffix(mime string) string {
	switch mime {
	case "text/plain":
		return ".txt"
	case "text/csv":
		return ".csv"
	case "text/markdown":
		return ".md"
	case "application/json":
		return ".json"
	default:
		return ""
	}
}

func artifactName(resourceURI, mime string) (string, bool) {
	parsed, err := url.Parse(resourceURI)
	if err != nil || len(resourceURI) > 2048 || !parsed.IsAbs() || parsed.Host == "" ||
		strings.EqualFold(parsed.Scheme, "file") || parsed.User != nil ||
		drivers.ForbiddenPath(parsed.Host+"/"+parsed.Path) {
		return "", false
	}
	name := path.Base(parsed.Path)
	if name == "." || name == "/" || len(name) > 120 || strings.ContainsAny(name, "\\:") || strings.ContainsFunc(name, unicode.IsControl) {
		return "artifact" + textArtifactSuffix(mime), true
	}
	return name, true
}

var _ drivers.MediaSession = (*conversation)(nil)
