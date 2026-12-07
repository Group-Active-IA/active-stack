package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	maxQuestions    = 4
	maxOptions      = 4
	maxQuestionText = 600
	maxAnswerText   = 600
	maxToolInput    = 4 << 10
)

// questionApproval turns the agent's AskUserQuestion call into a question for the person.
func questionApproval(e wireEvent) (drivers.Approval, bool) {
	var input struct {
		Questions []struct {
			Question    string `json:"question"`
			Header      string `json:"header"`
			MultiSelect bool   `json:"multiSelect"`
			Options     []struct {
				Label       string `json:"label"`
				Description string `json:"description"`
			} `json:"options"`
		} `json:"questions"`
	}
	if json.Unmarshal(e.Request.Input, &input) != nil || len(input.Questions) == 0 || len(input.Questions) > maxQuestions {
		return drivers.Approval{}, false
	}
	result := drivers.Approval{ID: e.RequestID, Kind: drivers.KindQuestion, Tool: e.Request.Tool, Questions: []drivers.Question{}}
	seen := map[string]bool{}
	for _, q := range input.Questions {
		if q.Question == "" || len(q.Question) > maxQuestionText || len(q.Header) > 64 || seen[q.Question] ||
			len(q.Options) < 1 || len(q.Options) > maxOptions || !utf8.ValidString(q.Question+q.Header) {
			return drivers.Approval{}, false
		}
		seen[q.Question] = true
		question := drivers.Question{Question: q.Question, Header: q.Header, MultiSelect: q.MultiSelect, Options: []drivers.QuestionOption{}}
		for _, o := range q.Options {
			if o.Label == "" || len(o.Label) > 200 || len(o.Description) > maxQuestionText || !utf8.ValidString(o.Label+o.Description) {
				return drivers.Approval{}, false
			}
			question.Options = append(question.Options, drivers.QuestionOption{Label: o.Label, Description: o.Description})
		}
		result.Questions = append(result.Questions, question)
	}
	return result, true
}

// toolApproval shows any other tool the agent wants to use (for example an MCP
// tool) with its parameters, so the person decides knowing what it will do.
func toolApproval(e wireEvent) (drivers.Approval, bool) {
	name := e.Request.Tool
	if name == "" || len(name) > 200 || !utf8.ValidString(name) || len(e.Request.Input) > maxToolInput {
		return drivers.Approval{}, false
	}
	var compact bytes.Buffer
	if len(e.Request.Input) > 0 {
		if json.Compact(&compact, e.Request.Input) != nil {
			return drivers.Approval{}, false
		}
	}
	return drivers.Approval{ID: e.RequestID, Kind: drivers.KindTool, Tool: name, Input: compact.String()}, true
}

// validAnswers accepts one answer per question the agent asked and nothing else.
// A person may type their own text instead of choosing an option.
func validAnswers(questions []drivers.Question, answers map[string]string) bool {
	if len(answers) != len(questions) {
		return false
	}
	for _, q := range questions {
		answer, ok := answers[q.Question]
		if !ok || strings.TrimSpace(answer) == "" || len(answer) > maxAnswerText || !utf8.ValidString(answer) {
			return false
		}
	}
	return true
}

// Answer passes the person's answers to the question with the given request id.
func (s *conversation) Answer(ctx context.Context, id string, answers map[string]string) error {
	if answers == nil {
		return drivers.ErrInvalid
	}
	return s.request(ctx, action{requestID: id, decision: drivers.Allow, answers: answers})
}

var _ drivers.AnswerSession = (*conversation)(nil)
