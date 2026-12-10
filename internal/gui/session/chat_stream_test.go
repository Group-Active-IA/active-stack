package session

import (
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestChatCoalescesDeltasAndCompletedReplacesThem(t *testing.T) {
	c := &chat{}
	c.appendEvent(drivers.Event{Type: "turn.started"})
	for _, text := range []string{"a", "ab", "abc"} {
		c.appendEvent(drivers.Event{Type: "assistant.delta", ID: "m#0", Text: text})
	}
	if len(c.events) != 2 || c.events[1].Text != "abc" || c.events[1].Sequence != 4 {
		t.Fatalf("events = %+v", c.events)
	}
	out, err := c.output(3)
	if err != nil || out.Dropped || len(out.Events) != 1 || out.Events[0].Text != "abc" {
		t.Fatalf("output = %+v %v", out, err)
	}
	c.appendEvent(drivers.Event{Type: "assistant.completed", ID: "m#0", Text: "abc."})
	if len(c.events) != 2 || c.events[1].Type != "assistant.completed" {
		t.Fatalf("events = %+v", c.events)
	}
	if c.eventText != chatTextSize(c.events[0].Event)+chatTextSize(c.events[1].Event) {
		t.Fatal("size accounting drifted")
	}
}

func TestChatNeverCoalescesControlEventsAndCountsToolOutput(t *testing.T) {
	c := &chat{}
	c.appendEvent(drivers.Event{Type: "tool.result", ID: "t", Output: strings.Repeat("x", 100)})
	c.appendEvent(drivers.Event{Type: "tool.result", ID: "t", Output: "y"})
	if len(c.events) != 2 || c.eventText < 100 {
		t.Fatalf("events = %d size = %d", len(c.events), c.eventText)
	}
	for range maxChatEvents + 5 {
		c.appendEvent(drivers.Event{Type: "tool.used"})
	}
	if out, _ := c.output(0); !out.Dropped {
		t.Fatal("a reader behind the evicted events was not told")
	}
}
