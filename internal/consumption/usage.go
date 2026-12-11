// Package consumption projects normalized usage without session content.
package consumption

import (
	"math/big"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const maxSessions = 128

type Snapshot struct {
	ID         string         `json:"id"`
	Agent      string         `json:"agent"`
	Usage      *drivers.Usage `json:"usage"`
	Equivalent *Equivalent    `json:"equivalent"`
	ObservedAt time.Time      `json:"observedAt"`
}

type Equivalent struct {
	USD       string `json:"usd"`
	Tier      string `json:"tier"`
	Source    string `json:"source"`
	CheckedOn string `json:"checkedOn"`
}

type Store struct {
	mu   sync.Mutex
	rows []Snapshot
}

func (s *Store) Observe(id, agent string, usage *drivers.Usage, observed time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	row := Snapshot{ID: id, Agent: agent, Usage: usage, Equivalent: cost(usage), ObservedAt: observed.UTC()}
	for i, prior := range s.rows {
		if prior.ID == id {
			s.rows[i] = row
			return
		}
	}
	if len(s.rows) == maxSessions {
		copy(s.rows, s.rows[1:])
		s.rows = s.rows[:maxSessions-1]
	}
	s.rows = append(s.rows, row)
}

func (s *Store) List() []Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows := make([]Snapshot, len(s.rows))
	for i := range s.rows {
		rows[i] = s.rows[len(s.rows)-1-i]
	}
	return rows
}

// price is USD per million tokens, in cents so the math stays integer.
type price struct{ input, cached, output int64 }

// prices lists only models whose rates were read on OpenAI's official pages
// (standard tier, short context: up to 272K input tokens), from the Standard
// table of https://developers.openai.com/api/docs/pricing, checked 2026-12-11. A model missing here
// has no equivalent cost: it is never priced as another model. Add a row only
// with a source and date; when OpenAI changes a rate, update the row and checkedOn.
var prices = map[string]price{
	"gpt-6.2-sol":  {input: 200, cached: 10, output: 1000},
	"gpt-6-luna":   {input: 10, cached: 1, output: 50},
	"gpt-5.6-luna": {input: 20, cached: 2, output: 120},
}

const (
	pricesCheckedOn = "2026-12-11"
	pricingSource   = "https://developers.openai.com/api/docs/pricing"
)

func cost(u *drivers.Usage) *Equivalent {
	if u == nil || !u.Subscription || !u.Cumulative ||
		u.InputTokens == nil || u.OutputTokens == nil || u.CachedInputTokens == nil || u.CacheWriteInputTokens == nil {
		return nil
	}
	p, known := prices[u.Model]
	if !known {
		return nil
	}
	input, output := *u.InputTokens, *u.OutputTokens
	cached, written := *u.CachedInputTokens, *u.CacheWriteInputTokens
	// The entire thread being below the per-request threshold proves that
	// no request crossed it. Cache writes need their retention split.
	if input < 0 || input > 272000 || output < 0 || cached < 0 || cached > input || written != 0 {
		return nil
	}
	// USD per million expressed in cents, divided only after summing.
	total := new(big.Int).Mul(big.NewInt(output), big.NewInt(p.output))
	total.Add(total, big.NewInt((input-cached)*p.input+cached*p.cached))
	usd := new(big.Rat).SetFrac(total, big.NewInt(100_000_000))
	return &Equivalent{
		USD: usd.FloatString(8), Tier: "standard-short-context",
		Source: pricingSource, CheckedOn: pricesCheckedOn,
	}
}
