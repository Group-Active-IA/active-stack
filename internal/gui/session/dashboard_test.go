package session

import (
	"testing"
	"time"
)

func TestDashboardSessionsIncludesOnlyRunningSessionsAndUnexpiredReviews(t *testing.T) {
	now := time.Now()
	manager := &Manager{
		sessions: map[string]*active{
			"one":   {info: Session{ID: "one", Agent: "codex", ProjectID: "project", Running: true}},
			"two":   {info: Session{ID: "two", Agent: "codex", ProjectID: "project"}},
			"other": {info: Session{ID: "other", ProjectID: "other", Running: true}},
		},
		chats: map[string]*chat{
			"review":  {id: "review", project: "project", running: true, pending: &pendingChatApproval{ExpiresAt: now.Add(time.Minute)}},
			"expired": {id: "expired", project: "project", running: true, pending: &pendingChatApproval{ExpiresAt: now.Add(-time.Minute)}},
			"ended":   {id: "ended", project: "project", pending: &pendingChatApproval{ExpiresAt: now.Add(time.Minute)}},
		},
	}
	got := manager.DashboardSessions()
	sessions := got["project"]
	if len(sessions) != 3 || sessions[0].ID != "expired" || sessions[0].NeedsReview ||
		sessions[1].ID != "one" || sessions[1].Kind != "terminal" ||
		sessions[2].ID != "review" || !sessions[2].NeedsReview || sessions[2].Kind != "chat" {
		t.Fatalf("dashboard sessions = %+v", sessions)
	}
	if len(got["other"]) != 1 || got["other"][0].ID != "other" {
		t.Fatalf("other project = %+v", got["other"])
	}
}
