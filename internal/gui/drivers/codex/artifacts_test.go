package codex

import (
	"bufio"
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

func TestLargeGeneratedImagesOverWire(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		width                       int
		oversizedFrame, unavailable bool
	}{
		{name: "689KiB", width: 587},
		{name: "900KiB", width: 768, oversizedFrame: true},
		{name: "3.4MiB", width: 2968, oversizedFrame: true},
		{name: "over 5MiB", width: 4450, oversizedFrame: true, unavailable: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := parityFixture()
			defer c.stop()
			bitmap := image.NewNRGBA(image.Rect(0, 0, tc.width, 400))
			for i := 3; i < len(bitmap.Pix); i += 4 {
				bitmap.Pix[i] = 0xff
			}
			var pngBytes bytes.Buffer
			if err := (&png.Encoder{CompressionLevel: png.NoCompression}).Encode(&pngBytes, bitmap); err != nil {
				t.Fatal(err)
			}
			if pngBytes.Len() <= 512<<10 || (pngBytes.Len() > maxGeneratedImage) != tc.unavailable {
				t.Fatalf("unexpected fixture weight: %d", pngBytes.Len())
			}
			encoded := base64.StdEncoding.EncodeToString(pngBytes.Bytes())
			sendArtifactItem(t, c, "item/started", "t", "u", `{"type":"imageGeneration","id":"gen"}`)
			used := <-c.events
			wire := fmt.Sprintf(`{"method":"item/completed","params":{"threadId":"t","turnId":"u","item":{"type":"imageGeneration","id":"gen","status":"completed","result":"data:image/png;base64,%s"}}}`, encoded)
			if got := len(wire) > drivers.MaxWireLine; got != tc.oversizedFrame {
				t.Fatalf("fixture wire has %d bytes, oversized=%v", len(wire), got)
			}
			if tc.oversizedFrame {
				// An unrelated result with identical size must still warn and skip.
				c.receiveWireLine([]byte(strings.Replace(wire, "imageGeneration", "dynamicToolCall", 1)), false)
				if event := <-c.events; event.Type != "protocol.warning" {
					t.Fatalf("unexpected event for oversized ordinary result: %+v", event)
				}
			}
			line, tooLong, err := drivers.ReadLine(bufio.NewReader(strings.NewReader(wire+"\n")), max(maxWireWithImages, maxWireWithGeneratedImage))
			if err != nil || tooLong {
				t.Fatalf("failed to read %d-byte native frame: tooLong=%v, err=%v", len(wire), tooLong, err)
			}
			c.receiveWireLine(line, tooLong)
			select {
			case result := <-c.events:
				if result.Type != "tool.result" || result.ID != used.ID || result.ArtifactUnavailable != tc.unavailable {
					t.Fatalf("unexpected result: %+v", result)
				}
				if tc.unavailable {
					if len(result.Images) != 0 {
						t.Fatal("an image above the artifact limit was exposed")
					}
					return
				}
				if len(result.Images) != 1 {
					t.Fatalf("expected a media reference: %+v", result)
				}
				data, _, ok := c.Media(result.Images[0].ID)
				if !ok || !bytes.Equal(data, pngBytes.Bytes()) {
					t.Fatalf("content mismatch: %d vs %d bytes", len(data), pngBytes.Len())
				}
			default:
				t.Fatal("the native result produced no visible event")
			}
		})
	}
}

func TestDiscardedGenerationMarksOnlyItsOwnCardUnavailable(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	const valid = `{"type":"imageGeneration","id":"valid"}`
	const dropped = `{"type":"imageGeneration","id":"dropped"}`
	sendArtifactItem(t, c, "item/started", "t", "u", valid)
	validStart := <-c.events
	sendArtifactItem(t, c, "item/started", "t", "u", dropped)
	droppedStart := <-c.events

	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	item := fmt.Sprintf(`{"type":"imageGeneration","id":"valid","result":%q}`, base64.StdEncoding.EncodeToString(pngBytes.Bytes()))
	sendArtifactItem(t, c, "item/completed", "t", "u", item)
	if got := <-c.events; got.ID != validStart.ID || len(got.Images) != 1 || got.ArtifactUnavailable {
		t.Fatalf("valid result: %+v", got)
	}

	const endTurn = `{"method":"turn/completed","params":{"threadId":"t","turn":{"id":"u","status":"completed"}}}`
	limit := max(maxWireWithImages, maxWireWithGeneratedImage)
	wire := `{"method":"item/completed","params":{"threadId":"t","turnId":"u","item":{"type":"imageGeneration","id":"dropped","result":"` +
		strings.Repeat("A", limit) + `"}}}` + "\n" + endTurn + "\n"
	reader := bufio.NewReader(strings.NewReader(wire))
	line, tooLong, err := drivers.ReadLine(reader, limit)
	if err != nil || !tooLong {
		t.Fatalf("overlong image: tooLong=%v, err=%v", tooLong, err)
	}
	c.receiveWireLine(line, tooLong)
	if got := <-c.events; got.Type != "protocol.warning" {
		t.Fatalf("discarded frame: %+v", got)
	}
	line, tooLong, err = drivers.ReadLine(reader, limit)
	if err != nil || tooLong {
		t.Fatalf("next frame: tooLong=%v, err=%v", tooLong, err)
	}
	c.receiveWireLine(line, tooLong)
	if got := <-c.events; got.Type != "tool.result" || got.ID != droppedStart.ID || !got.ArtifactUnavailable {
		t.Fatalf("pending card result: %+v", got)
	}
	if got := <-c.events; got.Type != "turn.completed" || len(c.events) != 0 {
		t.Fatalf("unexpected events at turn end: %+v", got)
	}
}

func TestArtifactLimitIgnoresPlainToolText(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	picture := artifactContent{Type: "image", MimeType: drivers.MediaPNG, Data: base64.StdEncoding.EncodeToString(pngBytes.Bytes())}
	parts := make([]artifactContent, 0, maxArtifacts+2)
	for range maxArtifacts {
		parts = append(parts, picture)
	}
	parts = append(parts, artifactContent{Type: "text"})
	var result drivers.Event
	c.addArtifactContent(&result, parts)
	if len(result.Images) != maxArtifacts || result.ArtifactUnavailable {
		t.Fatalf("plain tool text changed artifact status: %+v", result)
	}
	c.addArtifactContent(&result, []artifactContent{picture})
	if len(result.Images) != maxArtifacts || !result.ArtifactUnavailable {
		t.Fatalf("extra artifact did not set the unavailable state: %+v", result)
	}
}

func TestMCPArtifactResultDoesNotOverrideFailure(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	sendArtifactItem(t, c, "item/started", "t", "u", `{"type":"mcpToolCall","id":"mcp","server":"fixture","tool":"capture"}`)
	if started := <-c.events; started.ID != "mcpToolCall:1:umcp" {
		t.Fatalf("unexpected MCP event ID: %q", started.ID)
	}
	sendArtifactItem(t, c, "item/completed", "t", "u", `{"type":"mcpToolCall","id":"mcp","server":"fixture","tool":"capture","status":"failed","mcpAppResourceUri":"ui://fixture/results"}`)
	if len(c.events) != 1 {
		t.Fatalf("expected one MCP failure event, got %d", len(c.events))
	}
	if failed := <-c.events; failed.Type != "tool.result" || failed.ID != "mcpToolCall:1:umcp" ||
		!failed.Failed || failed.ArtifactUnavailable {
		t.Fatalf("unexpected MCP failure: %+v", failed)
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
	c.addArtifactImage(&out, drivers.MediaPNG, base64.StdEncoding.EncodeToString(data), maxArtifactImage)
	if !out.ArtifactUnavailable || len(out.Images) != 0 {
		t.Fatalf("oversized raster was accepted: %+v", out)
	}
}

func sendArtifactItem(t *testing.T, c *conversation, method, thread, turn, item string) {
	t.Helper()
	receiveJSON(t, c, fmt.Sprintf(`{"method":%q,"params":{"threadId":%q,"turnId":%q,"item":%s}}`, method, thread, turn, item))
}
