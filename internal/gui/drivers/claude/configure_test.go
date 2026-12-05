package claude

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// answerLikeTheCLI plays the part of the process: it reads each control request
// the driver writes and gives back the reply the test decides.
func answerLikeTheCLI(t *testing.T, s *conversation, subtype string, seen chan<- map[string]any) {
	t.Helper()
	go func() {
		for {
			select {
			case <-s.ctx.Done():
				return
			case value := <-s.write:
				data, _ := json.Marshal(value)
				var sent struct {
					RequestID string         `json:"request_id"`
					Request   map[string]any `json:"request"`
				}
				_ = json.Unmarshal(data, &sent)
				seen <- sent.Request
				var reply wireEvent
				reply.Type = "control_response"
				reply.Response.Subtype, reply.Response.RequestID = subtype, sent.RequestID
				s.answered(reply)
			}
		}
	}()
}

func configurable(t *testing.T) *conversation {
	s, _, _ := fixture(t)
	s.waiters = make(map[string]chan error)
	s.model, s.effort = "opus", "low"
	return s
}

func TestConfigureChangesModelAndEffortOnlyAfterTheCLIConfirms(t *testing.T) {
	s := configurable(t)
	seen := make(chan map[string]any, 4)
	answerLikeTheCLI(t, s, "success", seen)
	if err := s.Configure(context.Background(), drivers.ModelSelection{Model: "sonnet", Effort: "high"}); err != nil {
		t.Fatal(err)
	}
	first, second := <-seen, <-seen
	if first["subtype"] != "apply_flag_settings" || first["settings"].(map[string]any)["effortLevel"] != "high" ||
		second["subtype"] != "set_model" || second["model"] != "sonnet" {
		t.Fatalf("requests = %v, %v", first, second)
	}
	if got := s.Details(); got.Model != "sonnet" || got.Effort != "high" {
		t.Fatalf("details = %+v", got)
	}
}

func TestConfigureKeepsWhatWasShownWhenTheCLIRefuses(t *testing.T) {
	s := configurable(t)
	answerLikeTheCLI(t, s, "error", make(chan map[string]any, 4))
	err := s.Configure(context.Background(), drivers.ModelSelection{Model: "sonnet", Effort: "high"})
	if !errors.Is(err, drivers.ErrInvalid) {
		t.Fatalf("error = %v", err)
	}
	if got := s.Details(); got.Model != "opus" || got.Effort != "low" {
		t.Fatalf("details after a refusal = %+v", got)
	}
}

func TestConfigureRejectsUnknownValuesWithoutTalkingToTheCLI(t *testing.T) {
	s := configurable(t)
	for _, selection := range []drivers.ModelSelection{
		{}, {Model: "no-existe"}, {Effort: "enorme"}, {Model: "sonnet", Effort: "x y"},
	} {
		if err := s.Configure(context.Background(), selection); !errors.Is(err, drivers.ErrInvalid) {
			t.Fatalf("%+v: error = %v", selection, err)
		}
	}
	select {
	case value := <-s.write:
		t.Fatalf("a request reached the CLI: %v", value)
	case <-time.After(20 * time.Millisecond):
	}
}

func TestStartedChatReceivesTheEffortFlag(t *testing.T) {
	if _, err := New("claude").StartWithSelection(context.Background(), drivers.SessionSpec{Directory: t.TempDir()},
		drivers.ModelSelection{Effort: "enorme"}); !errors.Is(err, drivers.ErrInvalid) {
		t.Fatalf("unknown effort accepted: %v", err)
	}
}
