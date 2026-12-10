package session

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type answerSession struct {
	drivers.Session
	got map[string]string
	err error
}

func (s *answerSession) Answer(_ context.Context, _ string, answers map[string]string) error {
	s.got = answers
	return s.err
}

func askChat(session drivers.Session) *chat {
	c := &chat{running: true, session: session, approvalsSeen: map[string]struct{}{}, approvalTTL: time.Minute,
		capabilities: drivers.Capabilities{Approvals: true, Diff: true}}
	c.trackApproval(&drivers.Approval{ID: "q1", Kind: drivers.KindQuestion, Tool: "AskUserQuestion",
		Questions: []drivers.Question{{Question: "¿Color?", Options: []drivers.QuestionOption{{Label: "Rojo"}}}}})
	return c
}

func TestAQuestionIsRegisteredWithoutAFileAndAnsweredNotApproved(t *testing.T) {
	session := &answerSession{}
	c := askChat(session)
	if c.pending == nil || c.pending.Kind != drivers.KindQuestion {
		t.Fatalf("pending = %+v", c.pending)
	}
	if time.Until(c.pending.ExpiresAt) < 5*time.Minute {
		t.Fatalf("a question must wait for the person: %v", time.Until(c.pending.ExpiresAt))
	}
	if err := c.answer(context.Background(), "q1", map[string]string{"¿Color?": "Rojo"}); err != nil {
		t.Fatal(err)
	}
	if session.got["¿Color?"] != "Rojo" || c.pending != nil {
		t.Fatalf("answers = %v pending = %+v", session.got, c.pending)
	}
}

func TestOnlyAQuestionTakesAnswersAndAnUnknownRequestIsGone(t *testing.T) {
	c := askChat(&answerSession{})
	if err := c.answer(context.Background(), "otro", map[string]string{"a": "b"}); !errors.Is(err, drivers.ErrRequestGone) {
		t.Fatalf("unknown id: %v", err)
	}
	if err := c.answer(context.Background(), "q1", nil); !errors.Is(err, drivers.ErrInvalid) {
		t.Fatalf("no answers: %v", err)
	}
	c.pending.Kind = drivers.KindTool
	if err := c.answer(context.Background(), "q1", map[string]string{"a": "b"}); !errors.Is(err, drivers.ErrRequestGone) {
		t.Fatalf("a tool request is not a question: %v", err)
	}
}

func TestAQuestionStillReachesThePersonInReadOnlyButAToolDoesNot(t *testing.T) {
	c := askChat(&answerSession{})
	c.clearApproval()
	c.readOnly = true
	if register, deny := c.trackApproval(&drivers.Approval{ID: "q2", Kind: drivers.KindQuestion,
		Questions: []drivers.Question{{Question: "x", Options: []drivers.QuestionOption{{Label: "y"}}}}}); !register || deny {
		t.Fatalf("question in read-only: register=%v deny=%v", register, deny)
	}
	c.clearApproval()
	if register, deny := c.trackApproval(&drivers.Approval{ID: "t1", Kind: drivers.KindTool, Tool: "mcp__x__y", Input: "{}"}); register || !deny {
		t.Fatalf("tool in read-only: register=%v deny=%v", register, deny)
	}
}

func TestValidApprovalChecksEachKindByWhatItIs(t *testing.T) {
	if validApproval(".", drivers.Approval{Kind: drivers.KindQuestion}) {
		t.Fatal("a question with no questions is not valid")
	}
	if validApproval(".", drivers.Approval{Kind: drivers.KindTool}) || !validApproval(".", drivers.Approval{Kind: drivers.KindTool, Tool: "mcp__a__b", Input: "{}"}) {
		t.Fatal("a tool request needs a name")
	}
	plan := drivers.Approval{Kind: drivers.KindPlan, Tool: "ExitPlanMode", Plan: "## Plan"}
	if !validApproval(".", plan) {
		t.Fatal("a plan with text is valid")
	}
	for _, bad := range []drivers.Approval{{Kind: drivers.KindPlan, Tool: "ExitPlanMode"}, {Kind: drivers.KindPlan, Tool: "Bash", Plan: "x"},
		{Kind: drivers.KindPlan, Tool: "ExitPlanMode", Plan: "x", Path: "a"}, {Kind: drivers.KindPlan, Tool: "ExitPlanMode", Plan: strings.Repeat("x", maxApprovalText+1)}} {
		if validApproval(".", bad) {
			t.Fatalf("%+v must be refused", bad)
		}
	}
	if validApproval(".", drivers.Approval{Kind: drivers.KindQuestion, Path: "x", Questions: make([]drivers.Question, 1)}) {
		t.Fatal("a question must not carry a file")
	}
}
