package claude

import (
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// Lines trimmed from what Claude Code 2.1.319 wrote against a mock API that
// failed on purpose; only the fields the driver reads are kept.
const (
	syntheticQuota = `{"type":"assistant","message":{"id":"4c6f","model":"<synthetic>","role":"assistant","content":[{"type":"text","text":"You've hit your 5-hour limit · resets 4:14am (America/Argentina/Buenos_Aires)"}]},"parent_tool_use_id":null,"error":"rate_limit","is_api_error_message":true,"api_error_status":429,"api_error":"usage_limit_reached","api_error_params":{"rate_limit_info":{"status":"rejected","resetsAt":1796973284,"rateLimitType":"five_hour","isUsingOverage":false}}}`
	rateEvent      = `{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","resetsAt":1796973284,"rateLimitType":"five_hour","isUsingOverage":false}}`
	resultQuota    = `{"type":"result","subtype":"success","is_error":true,"api_error_status":429,"api_error":"usage_limit_reached","terminal_reason":"api_error","result":"You've hit your 5-hour limit · resets 4:14am (America/Argentina/Buenos_Aires)","total_cost_usd":0,"usage":{"input_tokens":0,"output_tokens":0}}`
)

func failureOfLines(t *testing.T, lines ...string) drivers.Event {
	t.Helper()
	s, p, _ := fixture(t)
	for _, line := range lines {
		if !p.decode(s, wire(t, line)) {
			t.Fatalf("the line closed the chat: %.80s", line)
		}
	}
	var failed *drivers.Event
	for len(s.events) > 0 {
		event := <-s.events
		switch event.Type {
		case "assistant.completed", "assistant.delta":
			t.Fatalf("the synthetic error message was shown as a reply: %q", event.Text)
		case "turn.failed":
			failed = &event
		}
	}
	if failed == nil {
		t.Fatal("no turn.failed event")
	}
	return *failed
}

func TestFailedResultCarriesAReasonAndTheReadableText(t *testing.T) {
	cases := []struct {
		name, reason, text string
		lines              []string
	}{
		{"context", drivers.FailContextExceeded, "Prompt is too long", []string{
			`{"type":"assistant","message":{"id":"a","model":"<synthetic>","content":[{"type":"text","text":"Prompt is too long · the request is ~241297 tokens (limit 200000)"}]},"is_api_error_message":true,"api_error_status":400}`,
			`{"type":"result","subtype":"success","is_error":true,"api_error_status":400,"terminal_reason":"prompt_too_long","result":"Prompt is too long · the request is ~241297 tokens (limit 200000) but this conversation is only ~7614 tokens — the rest is system prompt, tool definitions, and attachment content."}`}},
		{"pdf", drivers.FailPDFRejected, "PDF too large (max 100 pages, 20MB)", []string{
			`{"type":"assistant","message":{"id":"b","model":"<synthetic>","content":[{"type":"text","text":"PDF too large (max 100 pages, 20MB). Try reading the file a different way (e.g., extract text with pdftotext)."}]},"is_api_error_message":true,"api_error_status":400,"api_error":"pdf_too_large"}`,
			`{"type":"result","subtype":"success","is_error":true,"api_error_status":400,"api_error":"pdf_too_large","terminal_reason":"image_error","result":"PDF too large (max 100 pages, 20MB). Try reading the file a different way (e.g., extract text with pdftotext)."}`}},
		{"throttled", drivers.FailRateLimited, "temporarily limiting requests", []string{
			`{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","isUsingOverage":false}}`,
			`{"type":"result","subtype":"success","is_error":true,"api_error_status":429,"terminal_reason":"api_error","result":"API Error: Server is temporarily limiting requests (not your usage limit) · This request would exceed your account's rate limit."}`}},
		{"overloaded", drivers.FailOverloaded, "529 Overloaded", []string{
			`{"type":"result","subtype":"success","is_error":true,"api_error_status":529,"terminal_reason":"api_error","result":"API Error: 529 Overloaded. This is a server-side issue, usually temporary."}`}},
		{"other", drivers.FailOther, "boom", []string{
			`{"type":"result","subtype":"success","is_error":true,"api_error_status":500,"terminal_reason":"api_error","result":"boom"}`}},
		{"no text", drivers.FailOther, "", []string{`{"type":"result","subtype":"error_max_turns","is_error":false}`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			event := failureOfLines(t, c.lines...)
			if event.Reason != c.reason || !strings.Contains(event.Text, c.text) || event.ResetsAt != 0 {
				t.Fatalf("event = %+v", event)
			}
		})
	}
}

func TestUsageLimitKeepsWhenItEnds(t *testing.T) {
	for name, lines := range map[string][]string{
		"rate_limit_event first":     {rateEvent, syntheticQuota, resultQuota},
		"only the synthetic message": {syntheticQuota, resultQuota},
	} {
		t.Run(name, func(t *testing.T) {
			event := failureOfLines(t, lines...)
			if event.Reason != drivers.FailUsageLimit || event.ResetsAt != 1796973284 || !strings.Contains(event.Text, "5-hour limit") {
				t.Fatalf("event = %+v", event)
			}
		})
	}
}

func TestUsageLimitWithoutAResetTimeSaysNone(t *testing.T) {
	event := failureOfLines(t, `{"type":"rate_limit_event","rate_limit_info":{"status":"rejected"}}`, resultQuota)
	if event.Reason != drivers.FailUsageLimit || event.ResetsAt != 0 {
		t.Fatalf("event = %+v", event)
	}
}

func TestResetTimeDoesNotLeakIntoTheNextFailure(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, wire(t, rateEvent))
	p.decode(s, wire(t, resultQuota))
	p.turn = true
	p.decode(s, wire(t, resultQuota))
	var resets []int64
	for len(s.events) > 0 {
		if event := <-s.events; event.Type == "turn.failed" {
			resets = append(resets, event.ResetsAt)
		}
	}
	if len(resets) != 2 || resets[0] != 1796973284 || resets[1] != 0 {
		t.Fatalf("resetsAt = %v", resets)
	}
}

func TestFailureTextIsBoundedPlainText(t *testing.T) {
	long := strings.Repeat("palabra\n  ", 1000)
	event := failureOfLines(t, `{"type":"result","subtype":"success","is_error":true,"api_error_status":500,"result":"`+strings.ReplaceAll(long, "\n", `\n`)+`"}`)
	if len(event.Text) > maxFailureText || strings.ContainsAny(event.Text, "\n\r\t") || strings.Contains(event.Text, "  ") {
		t.Fatalf("text = %d bytes %q", len(event.Text), event.Text[:40])
	}
}

func TestRetriesAreReportedWhileTheTurnGoes(t *testing.T) {
	s, p, _ := fixture(t)
	if !p.decode(s, wire(t, `{"type":"system","subtype":"api_retry","attempt":2,"max_retries":10,"retry_delay_ms":1003,"error_status":529,"error":"overloaded"}`)) {
		t.Fatal("a retry closed the chat")
	}
	event := <-s.events
	if event.Type != "turn.retrying" || event.Retry == nil || *event.Retry != (drivers.Retry{Attempt: 2, Max: 10, DelayMs: 1003, Status: 529}) {
		t.Fatalf("event = %+v", event)
	}
	// Without an open turn, or without a count, there is nothing to say.
	p.turn = false
	p.decode(s, wire(t, `{"type":"system","subtype":"api_retry","attempt":1,"max_retries":10}`))
	p.turn = true
	p.decode(s, wire(t, `{"type":"system","subtype":"api_retry","attempt":0,"max_retries":0}`))
	if len(s.events) != 0 {
		t.Fatalf("unexpected events: %v", eventTypes(s))
	}
}

func TestSuccessfulResultStillCompletes(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, wire(t, rateEvent))
	p.decode(s, wire(t, `{"type":"result","subtype":"success","is_error":false}`))
	if got := strings.Join(eventTypes(s), " "); got != "turn.completed" {
		t.Fatalf("events = %s", got)
	}
}

// Seen with a mock API that rejected one document with a 400: the CLI retries
// without it, says so in a synthetic message and the turn ends successfully.
func TestRemovedDocumentIsReportedAndTheTurnStillCompletes(t *testing.T) {
	s, p, _ := fixture(t)
	for _, line := range []string{
		`{"type":"assistant","message":{"id":"9f8e","model":"<synthetic>","role":"assistant","content":[{"type":"text","text":"API Error: a document in the conversation could not be processed and was removed. Re-read the file with a different approach if you still need it."}]},"parent_tool_use_id":null,"error":"invalid_request","is_api_error_message":true,"api_error":"media_removed","api_error_params":{"media":"document","media_reason":"unprocessable"}}`,
		`{"type":"result","subtype":"success","is_error":false,"result":"Recibi un solo PDF.","usage":{"input_tokens":1,"output_tokens":1}}`,
	} {
		if !p.decode(s, wire(t, line)) {
			t.Fatalf("closed the chat: %.60s", line)
		}
	}
	var types []string
	var notice drivers.Event
	for len(s.events) > 0 {
		e := <-s.events
		types = append(types, e.Type)
		if e.Type == "turn.notice" {
			notice = e
		}
	}
	if notice.Reason != drivers.NoticeMediaRemoved || !strings.Contains(notice.Text, "could not be processed") {
		t.Fatalf("notice = %+v (events %v)", notice, types)
	}
	if types[len(types)-1] != "turn.completed" || strings.Contains(strings.Join(types, " "), "assistant.completed") {
		t.Fatalf("events = %v", types)
	}
}
