package session

import (
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func ptr(n int64) *int64 { return &n }

func TestChatTokensAddPerTurnAndReplaceCumulative(t *testing.T) {
	c := &chat{}
	if c.tokens.copy() != nil {
		t.Fatal("no tokens before the agent reports any")
	}
	c.addTokens(&drivers.Usage{})
	if c.tokens != nil {
		t.Fatal("an empty report must not invent a total")
	}
	c.addTokens(&drivers.Usage{InputTokens: ptr(100), OutputTokens: ptr(20)})
	c.addTokens(&drivers.Usage{InputTokens: ptr(50), OutputTokens: ptr(5)})
	if got := c.tokens.copy(); got.Input != 150 || got.Output != 25 {
		t.Fatalf("per-turn reports add up: %+v", got)
	}
	c.addTokens(&drivers.Usage{InputTokens: ptr(900), OutputTokens: ptr(90), Cumulative: true})
	if got := c.tokens.copy(); got.Input != 900 || got.Output != 90 {
		t.Fatalf("a cumulative report replaces the total: %+v", got)
	}
}
