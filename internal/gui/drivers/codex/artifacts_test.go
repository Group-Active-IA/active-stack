package codex

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"image"
	"image/png"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestArtifactMediaMatchesToolAndStaysInConversation(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(pngBytes.Bytes())
	for _, tc := range []struct {
		name, item, result string
	}{
		{"generated", `{"type":"imageGeneration","id":"1"}`, fmt.Sprintf(`,"status":"completed","result":"%s"`, encoded)},
		{"MCP", `{"type":"mcpToolCall","id":"2","server":"fixture","tool":"capture"}`, fmt.Sprintf(`,"result":{"content":[{"type":"image","mimeType":"image/png","data":"%s"}]}`, encoded)},
		{"dynamic", `{"type":"dynamicToolCall","id":"3","tool":"capture"}`, fmt.Sprintf(`,"contentItems":[{"type":"inputImage","imageUrl":"data:image/png;base64,%s"}]`, encoded)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			item := strings.TrimSuffix(tc.item, "}") + tc.result + "}"
			sendArtifactItem(t, c, "item/started", "t", "u", tc.item)
			used := <-c.events
			sendArtifactItem(t, c, "item/completed", "t", "u", item)
			out := <-c.events
			if used.Type != "tool.used" || out.Type != "tool.result" || used.ID == "" || used.ID != out.ID ||
				len(out.Images) != 1 || out.ArtifactUnavailable {
				t.Fatalf("tool event = %+v, result = %+v", used, out)
			}
			id := out.Images[0].ID
			data, mime, ok := c.Media(id)
			if !ok || mime != drivers.MediaPNG || !bytes.Equal(data, pngBytes.Bytes()) {
				t.Fatalf("stored image: %d bytes, %q, found=%v", len(data), mime, ok)
			}
			var different conversation
			if _, _, ok := different.Media(id); ok {
				t.Fatal("an unrelated chat could read these bytes")
			}
			marshaled, err := json.Marshal(out)
			if err != nil || bytes.Contains(marshaled, []byte(encoded)) {
				t.Fatal("event contains the complete image instead of its ID")
			}
			if tc.name == "generated" {
				// Transitional native items can contain both fields. The file reference takes precedence.
				item = strings.TrimSuffix(item, "}") + `,"fileId":"unavailable"}`
				sendArtifactItem(t, c, "item/completed", "t", "u", item)
				if out := <-c.events; !out.ArtifactUnavailable || len(out.Images) != 0 {
					t.Fatal("inline bytes were used despite a file reference")
				}
			}
		})
	}
}

func TestArtifactReferencesAndDisguisedImagesStayUnavailable(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	// Keep a valid text resource in a mixed result, but never fetch the remote resource or a local path.
	sendArtifactItem(t, c, "item/completed", "t", "u", `{"type":"mcpToolCall","id":"1","server":"fixture","tool":"capture","result":{"content":[
		{"type":"resource","resource":{"uri":"resource://fixture/report.csv","mimeType":"text/csv","text":"seed,count\npear,2"}},
		{"type":"resource","resource":{"uri":"resource://fixture/report.pdf","mimeType":"application/pdf","blob":"JVBERi0="}},
		{"type":"image","mimeType":"image/png","data":"PHNjcmlwdD4="},
		{"type":"image","mimeType":"image/webp","data":"UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA"},
		{"type":"resource_link","uri":"https://fixture.invalid/image.png"},
		{"type":"resource","resource":{"uri":"file:///not-authorized/report.csv","mimeType":"text/csv","text":"must not reach the chat"}},
		{"type":"resource","resource":{"uri":"resource://fixture/%2ECODEX/auth.json","mimeType":"application/json","text":"never forwarded"}},
		{"type":"resource","resource":{"uri":"./relative.txt","mimeType":"text/plain","text":"never forwarded"}}
	]}}`)
	out := <-c.events
	if !out.ArtifactUnavailable || len(out.Images) != 0 || len(out.TextArtifacts) != 1 ||
		out.TextArtifacts[0] != (drivers.TextArtifact{Name: "report.csv", Text: "seed,count\npear,2"}) {
		t.Fatalf("result = %+v", out)
	}

	for _, item := range []string{
		`{"type":"imageGeneration","id":"2","fileId":"unverified","savedPath":"/outside/image.png","status":"completed"}`,
		`{"type":"imageView","id":"3","path":"/outside/image.png"}`,
		`{"type":"dynamicToolCall","id":"4","tool":"capture","contentItems":[{"type":"inputImage","imageUrl":"https://fixture.invalid/image.png"}]}`,
		`{"type":"mcpToolCall","id":"5","server":"fixture","tool":"app","mcpAppUi":{"resourceUri":"ui://fixture/results"}}`,
	} {
		sendArtifactItem(t, c, "item/completed", "t", "u", item)
		if out := <-c.events; !out.ArtifactUnavailable || len(out.Images) != 0 || len(out.TextArtifacts) != 0 {
			t.Fatalf("result = %+v", out)
		}
	}
}

func TestArtifactEventsFromDetachedTurnAreIgnored(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	const item = `{"type":"imageView","id":"1","path":"/outside/image.png"}`
	sendArtifactItem(t, c, "item/completed", "different", "u", item)
	sendArtifactItem(t, c, "item/completed", "t", "previous", item)
	c.turn.interrupting = true
	sendArtifactItem(t, c, "item/completed", "t", "u", item)
	if len(c.events) != 0 {
		t.Fatal("late or unrelated artifact reached the current chat")
	}
}

func TestArtifactRejectsOversizedRasterDimensions(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	var tiny bytes.Buffer
	if err := png.Encode(&tiny, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	data := tiny.Bytes()
	// Replace the PNG's width and height in the IHDR chunk and refresh its CRC.
	binary.BigEndian.PutUint32(data[16:20], 8000)
	binary.BigEndian.PutUint32(data[20:24], 8000)
	binary.BigEndian.PutUint32(data[29:33], crc32.ChecksumIEEE(data[12:29]))
	var out drivers.Event
	c.addArtifactImage(&out, drivers.MediaPNG, base64.StdEncoding.EncodeToString(data))
	if !out.ArtifactUnavailable || len(out.Images) != 0 {
		t.Fatalf("oversized raster was accepted: %+v", out)
	}
}

func sendArtifactItem(t *testing.T, c *conversation, method, thread, turn, item string) {
	t.Helper()
	receiveJSON(t, c, fmt.Sprintf(`{"method":%q,"params":{"threadId":%q,"turnId":%q,"item":%s}}`, method, thread, turn, item))
}
