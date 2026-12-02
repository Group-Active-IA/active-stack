package session

import (
	"slices"
	"strings"
	"time"
)

// DashboardSession is the minimal status of a live panel session. A pending
// review is represented by a flag, without exposing its path or diff.
type DashboardSession struct {
	ID          string `json:"id"`
	Agent       string `json:"agent"`
	AgentName   string `json:"agentName"`
	Kind        string `json:"kind"`
	NeedsReview bool   `json:"needsReview"`
}

func (m *Manager) DashboardSessions() map[string][]DashboardSession {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make(map[string][]DashboardSession)
	for _, terminal := range m.sessions {
		terminal.mu.Lock()
		info := terminal.info
		terminal.mu.Unlock()
		if info.Running {
			result[info.ProjectID] = append(result[info.ProjectID], DashboardSession{
				ID: info.ID, Agent: info.Agent, AgentName: info.AgentName, Kind: "terminal",
			})
		}
	}
	now := time.Now()
	for _, c := range m.chats {
		c.mu.Lock()
		running := c.running
		needsReview := c.pending != nil && c.pending.ExpiresAt.After(now)
		c.mu.Unlock()
		if running {
			result[c.project] = append(result[c.project], DashboardSession{
				ID: c.id, Agent: c.agent, AgentName: c.agentName, Kind: "chat", NeedsReview: needsReview,
			})
		}
	}
	for _, sessions := range result {
		slices.SortFunc(sessions, func(a, b DashboardSession) int { return strings.Compare(a.ID, b.ID) })
	}
	return result
}
