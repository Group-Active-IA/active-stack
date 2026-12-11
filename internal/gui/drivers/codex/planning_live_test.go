package codex

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestLiveCodexPlanning(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_TEST_CODEX_LIVE") != "1" {
		t.Skip("requires an explicitly enabled Codex subscription integration test")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 75*time.Second)
	defer cancel()
	sess, err := New("codex").Start(ctx, drivers.SessionSpec{Directory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	planner := sess.(drivers.PlanningSession)
	if state := planner.PlanningState(); state == nil || !state.Available {
		t.Fatalf("native planning mode unavailable: %+v", state)
	}
	if _, err := planner.SetPlanningMode(ctx, "plan"); err != nil {
		t.Fatal(err)
	}
	prompt := "Prepare a concise proposed implementation plan for a small local CSV summary utility. " +
		"Before proposing the plan, use request_user_input to ask me to choose Go or Python. " +
		"After I answer, return the proposed plan. No file changes or shell commands are needed."
	if err := sess.Send(ctx, drivers.Message{Text: prompt}); err != nil {
		t.Fatal(err)
	}

	answered := false
	for {
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case event, ok := <-sess.Events():
			if !ok {
				t.Fatal("session ended before Plan completed")
			}
			switch event.Type {
			case "approval.requested":
				if event.Approval == nil || event.Approval.Kind != drivers.KindQuestion || len(event.Approval.Questions) != 1 || len(event.Approval.Questions[0].Options) == 0 {
					t.Fatalf("unexpected plan approval: %+v", event)
				}
				question := event.Approval.Questions[0]
				if err := sess.(drivers.AnswerSession).Answer(ctx, event.Approval.ID, map[string]string{question.Question: question.Options[0].Label}); err != nil {
					t.Fatal(err)
				}
				answered = true
			case "turn.failed":
				t.Fatal("native Plan turn failed")
			case "turn.completed":
				state := planner.PlanningState()
				if !answered || state.Status != "completed" || state.Proposal == "" || state.TurnID == "" {
					t.Fatalf("expected a structured answer followed by a proposal (answered %v, status %s, proposal bytes %d, turn id %v)", answered, state.Status, len(state.Proposal), state.TurnID != "")
				}
				t.Logf("native structured question answered and Plan received (%d proposal bytes)", len(state.Proposal))
				return
			}
		}
	}
}
