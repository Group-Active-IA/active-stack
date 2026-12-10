package codex

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWebSourcesAreBoundedAndCorrelatedToActiveSearch(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	receiveJSON(t, c, `{"method":"item/started","params":{"threadId":"t","turnId":"u","item":{"type":"webSearch","id":"search","query":"confidential query"}}}`)
	started := <-c.events
	if started.Type != "tool.used" || started.Text != "WebSearch" || started.ID == "" || started.Reason != "" {
		t.Fatalf("start = %+v", started)
	}
	late := `{"method":"item/completed","params":{"threadId":"t","turnId":"old","item":{"type":"webSearch","id":"search","action":{"type":"openPage","url":"https://stale.example.com/"}}}}`
	receiveJSON(t, c, late)
	receiveJSON(t, c, strings.Replace(late, `"threadId":"t","turnId":"old"`, `"threadId":"other","turnId":"u"`, 1))
	if len(c.events) != 0 {
		t.Fatal("unrelated search replaced the current tool result")
	}
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"u","item":{"type":"webSearch","id":"search","query":"confidential query","action":{"type":"openPage","url":"https://example.org/reference?token=classified#note"},"results":[{"url":"https://DOCS.example.org/guide?key=private","title":"Documentation","domain":"untrusted-label.example.org","snippet":"confidential snippet"},{"url":"https://DOCS.example.org/guide?key=private"},{"url":"https://docs.example.org/guide#here"},{"url":"https://docs.example.org/guide","title":"Documentation"},{"url":"file:///private/project"},{"url":4},false,{"url":"http://localhost:80/"}]}}}`)
	result := <-c.events
	if result.Type != "tool.result" || result.ID != started.ID || result.WebSearch == nil || len(result.WebSearch.Sources) != 4 {
		t.Fatalf("result = %+v", result)
	}
	sources := result.WebSearch.Sources
	for _, index := range []int{0, 1, 3} {
		if sources[index].URL != "" || sources[index].Title != "" {
			t.Fatalf("private address should be display-only: %+v", sources[index])
		}
	}
	if sources[0].Host != "docs.example.org" || sources[1].Host != "docs.example.org" ||
		sources[2].Title != "Documentation" || sources[2].URL != "https://docs.example.org/guide" ||
		sources[3].Host != "example.org" {
		t.Fatalf("unexpected sources: %+v", sources)
	}
	wire, err := json.Marshal(result)
	if err != nil || strings.Contains(string(wire), "confidential") || strings.Contains(string(wire), "classified") ||
		strings.Contains(string(wire), "untrusted-label") || strings.Contains(string(wire), "key=private") || strings.Contains(string(wire), "#here") {
		t.Fatalf("private or untrusted data in normalized event: %s (%v)", wire, err)
	}
}

func TestWebSearchWithoutResultsAndFailedMCPAreDistinct(t *testing.T) {
	c := parityFixture()
	defer c.stop()
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"u","item":{"type":"webSearch","id":"search","action":{"type":"search","query":"private search"},"results":null}}}`)
	search := <-c.events
	if search.Failed || search.WebSearch == nil || len(search.WebSearch.Sources) != 0 {
		t.Fatalf("query-only search = %+v", search)
	}
	receiveJSON(t, c, `{"method":"item/started","params":{"threadId":"t","turnId":"u","item":{"type":"mcpToolCall","id":"mcp","server":"browser","tool":"inspect","status":"inProgress"}}}`)
	started := <-c.events
	receiveJSON(t, c, `{"method":"item/completed","params":{"threadId":"t","turnId":"u","item":{"type":"mcpToolCall","id":"mcp","status":"failed","error":{"message":"private error"}}}}`)
	failed := <-c.events
	if started.ID != "mcpToolCall:1:umcp" || failed.ID != started.ID || !failed.Failed || failed.WebSearch != nil || failed.Text != "" || failed.Output != "" {
		t.Fatalf("MCP failure = %+v", failed)
	}
}

func TestWebSourceRejectsNonWebOrLocalDestination(t *testing.T) {
	for _, raw := range []string{
		"javascript:alert(1)", "file:///tmp/test", "//example.org/path", "https://user:pass@example.org/",
		"https://127.0.0.1/", "https://0x7f.0.0.0x1/", "https://[::1]/", "https://127.1/",
		"https://router.local/", "http://ui.example.localhost/", "http://test.home.arpa/",
		"https://example.org:8080/", "https://example.org\\@evil.org/", "https://bad host.example/",
		"https://example.org/\nx", "https://localhost/", "http://example.org/" + strings.Repeat("x", maxSourceURL),
	} {
		if source, _, ok := normalizeWebSource(reportedWebSource{URL: raw}); ok {
			t.Fatalf("accepted %q: %+v", raw, source)
		}
	}
}

func TestWebSourceParametersIdentifyDistinctDisplayOnlySources(t *testing.T) {
	var event notification
	for _, address := range []string{
		"https://youtube.com/watch?v=abc",
		"https://youtube.com/watch?v=def",
		"https://api.example.org/item?id=1",
		"https://api.example.org/item?id=2",
		"https://api.example.org/item#part",
		"https://api.example.org/item#",
		"https://api.example.org/item?",
		"https://api.example.org/item?id=1",
	} {
		raw, err := json.Marshal(reportedWebSource{URL: address, Title: address})
		if err != nil {
			t.Fatal(err)
		}
		event.Item.SearchResults = append(event.Item.SearchResults, raw)
	}
	sources := webSources(event)
	if len(sources) != 7 {
		t.Fatalf("distinct destinations should remain separate: %+v", sources)
	}
	for _, source := range sources {
		if source.URL != "" || source.Title != "" || source.Host == "" {
			t.Fatalf("unsafe display-only source: %+v", source)
		}
	}
}

func TestWebSourceListAndTitleLimits(t *testing.T) {
	var event notification
	event.Item.SearchAction = json.RawMessage(`{"type":"openPage","url":"https://last.example.org/"}`)
	for i := range maxWebSources + 3 {
		raw, err := json.Marshal(reportedWebSource{
			URL:   "https://example.org/" + strings.Repeat("x", i),
			Title: strings.Repeat("é", maxSourceTitle),
		})
		if err != nil {
			t.Fatal(err)
		}
		event.Item.SearchResults = append(event.Item.SearchResults, raw)
	}
	sources := webSources(event)
	if len(sources) != maxWebSources {
		t.Fatalf("source count = %d, want %d", len(sources), maxWebSources)
	}
	if len(sources[0].Title) > maxSourceTitle+len("…") || !strings.HasSuffix(sources[0].Title, "…") {
		t.Fatalf("unexpected title truncation: %q", sources[0].Title)
	}
}
