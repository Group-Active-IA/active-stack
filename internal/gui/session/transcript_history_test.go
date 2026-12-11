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

func TestReadHistoryMarksCompactionAndSkipsItsSummary(t *testing.T) {
	root := writeTranscript(t,
		`{"type":"user","message":{"content":"antes"}}`,
		`{"type":"assistant","message":{"model":"claude-sonnet-5-5","content":[{"type":"text","text":"respuesta"}]}}`,
		`{"type":"system","subtype":"compact_boundary","isMeta":true,"content":"Conversation compacted","compactMetadata":{"trigger":"manual"}}`,
		`{"type":"user","isVisibleInTranscriptOnly":true,"isCompactSummary":true,"message":{"content":"This session is being continued from a previous conversation <system-reminder>secreto</system-reminder>"}}`,
		`{"type":"user","isCompactSummary":true,"message":{"content":[{"type":"text","text":"resumen largo"}]}}`,
		`{"type":"user","message":{"content":[{"type":"text","text":"<system-reminder>\nrecordatorio interno\n</system-reminder>"},{"type":"text","text":"después"}]}}`,
		`{"type":"user","message":{"content":"visible <system-reminder>otro recordatorio</system-reminder>"}}`,
	)
	events := readHistory(root, transcriptID)
	var kinds, texts []string
	for _, e := range events {
		kinds, texts = append(kinds, e.Type), append(texts, e.Text)
		if !e.History || strings.Contains(e.Text, "system-reminder") || strings.Contains(e.Text, "recordatorio") ||
			strings.Contains(e.Text, "continued from") || strings.Contains(e.Text, "resumen") {
			t.Fatalf("raw notice leaked: %+v", e)
		}
	}
	want := []string{"user.message", "assistant.completed", "history.compacted", "user.message", "user.message"}
	if strings.Join(kinds, ",") != strings.Join(want, ",") || texts[3] != "después" || texts[4] != "visible" || texts[2] != "" {
		t.Fatalf("kinds = %v, texts = %q", kinds, texts)
	}
}

func TestReadHistoryModelIsTheLastRealAssistantModel(t *testing.T) {
	root := writeTranscript(t,
		`{"type":"assistant","message":{"model":"claude-sonnet-5-5","content":[{"type":"text","text":"a"}]}}`,
		`{"type":"assistant","message":{"model":"claude-haiku-5-5","content":[{"type":"tool_use","name":"Read","input":{}}]}}`,
		`{"type":"assistant","isSidechain":true,"message":{"model":"claude-opus-5-5","content":[{"type":"text","text":"sub"}]}}`,
		`{"type":"assistant","message":{"model":"<synthetic>","content":[{"type":"text","text":"error de red"}]}}`,
	)
	if _, model := readHistoryModel(root, transcriptID); model != "claude-haiku-5-5" {
		t.Fatalf("model = %q", model)
	}
	if _, model := readHistoryModel(writeTranscript(t, `{"type":"user","message":{"content":"hola"}}`), transcriptID); model != "" {
		t.Fatalf("model without assistant = %q", model)
	}
}
