package claude

import (
	"context"
	"encoding/json"
	"os"
	"testing"
)

func TestModelsComeFromTheCLI(t *testing.T) {
	s, p, _ := fixture(t)
	var event wireEvent
	raw := `{"type":"control_response","response":{"subtype":"success","request_id":"catalog-initialize","response":{"commands":[],"models":[
		{"value":"default","displayName":"Default"},{"value":"fable","displayName":"Fable 5.2"},
		{"value":"sonnet","displayName":"Sonnet 5.5"},{"value":"claude-old","displayName":"Old","overflow":true},
		{"value":"--bad","displayName":"Bad"}]}}}`
	if err := json.Unmarshal([]byte(raw), &event); err != nil {
		t.Fatal(err)
	}
	if !p.decode(s, event) {
		t.Fatal("catalog ended the session")
	}
	got := (<-s.events).Catalog.Models
	if len(got) != 3 || got[0].ID != "fable" || got[0].Name != "Fable 5.2" || got[1].ID != "sonnet" || got[0].Overflow ||
		got[2].ID != "claude-old" || !got[2].Overflow {
		t.Fatalf("models = %+v", got)
	}
}

func TestLiveDiscoverModels(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_LIVE") != "1" {
		t.Skip("set ACTIVE_STACK_LIVE=1 to run against the real Claude Code")
	}
	models, err := DiscoverModels(context.Background(), "claude")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range models {
		t.Logf("%s = %s", m.ID, m.Name)
	}
}

func TestResultReportsContextWindowAndUse(t *testing.T) {
	s, p, _ := fixture(t)
	p.turn = true
	for _, raw := range []string{
		`{"type":"assistant","message":{"id":"m1","content":[],"usage":{"input_tokens":10,"cache_read_input_tokens":5000,"cache_creation_input_tokens":90,"output_tokens":100}}}`,
		`{"type":"result","subtype":"success","usage":{"input_tokens":30,"output_tokens":200},"modelUsage":{"claude-x":{"contextWindow":200000}}}`,
	} {
		var event wireEvent
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			t.Fatal(err)
		}
		p.decode(s, event)
	}
	for event := range s.events {
		if event.Type != "usage.reported" {
			continue
		}
		u := event.Usage
		if u.ContextWindow == nil || *u.ContextWindow != 200000 || u.ContextUsed == nil || *u.ContextUsed != 5200 {
			t.Fatalf("usage = %+v", u)
		}
		return
	}
	t.Fatal("no usage report")
}
