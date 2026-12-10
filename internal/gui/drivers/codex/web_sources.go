package codex

import (
	"encoding/json"
	"net/url"
	"strings"
	"unicode"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	maxWebSources  = 8
	maxSourceURL   = 2048
	maxSourceTitle = 240
)

func webToolID(n notification) string {
	switch n.Item.Type {
	case "webSearch", "mcpToolCall":
		return toolItemEventID(n)
	default:
		return ""
	}
}

func (c *conversation) publishWebToolResult(n notification) {
	id := webToolID(n)
	if id == "" || c.turn == nil || c.turn.interrupting {
		return
	}
	switch n.Item.Type {
	case "mcpToolCall":
		if n.Item.Status == "failed" {
			c.emit(drivers.Event{Type: "tool.result", ID: id, Failed: true})
		}
	case "webSearch":
		c.emit(drivers.Event{Type: "tool.result", ID: id, WebSearch: &drivers.WebSearch{Sources: webSources(n)}})
	}
}

type reportedWebSource struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

func webSources(n notification) []drivers.WebSource {
	var sources []drivers.WebSource
	seen := map[string]bool{}
	for _, result := range n.Item.SearchResults[:min(len(n.Item.SearchResults), 128)] {
		var reported reportedWebSource
		if json.Unmarshal(result, &reported) != nil {
			continue
		}
		if source, key, ok := normalizeWebSource(reported); ok && !seen[key] {
			sources = append(sources, source)
			seen[key] = true
			if len(sources) == maxWebSources {
				return sources
			}
		}
	}
	var action struct{ Type, URL string }
	if json.Unmarshal(n.Item.SearchAction, &action) == nil && (action.Type == "openPage" || action.Type == "findInPage") {
		if source, key, ok := normalizeWebSource(reportedWebSource{URL: action.URL}); ok && !seen[key] {
			sources = append(sources, source)
		}
	}
	return sources
}

func normalizeWebSource(reported reportedWebSource) (drivers.WebSource, string, bool) {
	raw := reported.URL
	if len(raw) > maxSourceURL || strings.ContainsRune(raw, '\\') ||
		strings.ContainsFunc(raw, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) {
		return drivers.WebSource{}, "", false
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.User != nil || parsed.Host == "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return drivers.WebSource{}, "", false
	}
	if port := parsed.Port(); port != "" && !(parsed.Scheme == "https" && port == "443") && !(parsed.Scheme == "http" && port == "80") {
		return drivers.WebSource{}, "", false
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if !webHost(host) {
		return drivers.WebSource{}, "", false
	}
	parsed.Host = host
	address := parsed.String()
	// Retain the original address only as an in-memory deduplication key.
	// Query and fragments can identify a resource or contain private data.
	key := address
	if strings.HasSuffix(raw, "#") && parsed.Fragment == "" {
		key += "#"
	}
	if parsed.ForceQuery || parsed.RawQuery != "" || strings.ContainsRune(raw, '#') {
		return drivers.WebSource{Host: host}, key, true
	}
	title := strings.TrimSpace(reported.Title)
	if len(title) > maxSourceTitle {
		title = strings.ToValidUTF8(title[:maxSourceTitle], "") + "…"
	}
	return drivers.WebSource{URL: address, Host: host, Title: title}, key, true
}

func webHost(host string) bool {
	labels := strings.Split(host, ".")
	if len(host) > 253 || len(labels) < 2 {
		return false
	}
	suffix := labels[len(labels)-1]
	switch suffix {
	case "", "local", "localhost", "localdomain", "internal", "lan", "onion":
		return false
	}
	// A named domain excludes loopback and alternative numeric IP spellings.
	if suffix[0] < 'a' || suffix[0] > 'z' {
		return false
	}
	for _, label := range labels {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' ||
			strings.ContainsFunc(label, func(r rune) bool {
				return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-')
			}) {
			return false
		}
	}
	return !strings.HasSuffix(host, ".home.arpa")
}
