package session

import (
	"fmt"
	"strings"
	"testing"
)

func TestReadHistoryKeepsVisibleTextMarkedAsHistory(t *testing.T) {
	root := writeTranscript(t,
		`{"type":"user","message":{"content":"Hola"}}`,
		`{"type":"assistant","message":{"content":[{"type":"thinking","thinking":"secreto"},{"type":"text","text":"Buenas"}]}}`,
		`{"type":"user","isSidechain":true,"message":{"content":"de un subagente"}}`,
		`{"type":"user","isMeta":true,"message":{"content":"meta"}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","content":"datos"}]}}`,
	)
	events := readHistory(root, transcriptID)
	if len(events) != 2 || events[0].Type != "user.message" || events[0].Text != "Hola" ||
		events[1].Type != "assistant.completed" || events[1].Text != "Buenas" {
		t.Fatalf("events = %+v", events)
	}
	for _, e := range events {
		if !e.History || strings.Contains(e.Text, "secreto") {
			t.Fatalf("bad event %+v", e)
		}
	}
	if readHistory(root, "../x") != nil {
		t.Fatal("path-like id must be rejected")
	}
}

func TestReadHistoryKeepsTheLastMessagesWithinLimits(t *testing.T) {
	var lines []string
	for i := 0; i < maxHistoryMessages+20; i++ {
		lines = append(lines, fmt.Sprintf(`{"type":"user","message":{"content":"m%d"}}`, i))
	}
	events := readHistory(writeTranscript(t, lines...), transcriptID)
	if len(events) != maxHistoryMessages || events[len(events)-1].Text != fmt.Sprintf("m%d", maxHistoryMessages+19) {
		t.Fatalf("got %d events, last %q", len(events), events[len(events)-1].Text)
	}
	big := strings.Repeat("a", maxTranscriptText)
	lines = nil
	for i := 0; i < 40; i++ {
		lines = append(lines, fmt.Sprintf(`{"type":"user","message":{"content":%q}}`, big))
	}
	total := 0
	for _, e := range readHistory(writeTranscript(t, lines...), transcriptID) {
		total += len(e.Text)
	}
	if total > maxHistoryText {
		t.Fatalf("history text %d exceeds cap", total)
	}
}

func TestReadHistoryMarksMessagesThatCarriedAnAttachment(t *testing.T) {
	root := writeTranscript(t, bigAttachmentLine(10))
	events := readHistory(root, transcriptID)
	if len(events) != 1 || events[0].Text != "mirá este PDF" || !events[0].HistoryImage || !events[0].History {
		t.Fatalf("events = %+v", events)
	}
}
