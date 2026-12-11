package session

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/drivers/codex"
)

type isolatedScheduledTestSession struct {
	verify  func() error
	stream  chan drivers.Event
	prompt  string
	stopped bool
	closed  bool
}

func TestIsolatedCodexTransportNativeDoesNotUseInteractiveAccount(t *testing.T) {
	if runtime.GOOS != "darwin" || os.Getenv("ACTIVE_STACK_TEST_CODEX_LIVE") != "1" {
		t.Skip("requires an explicitly enabled macOS App Server integration test")
	}
	f := newExecutorFixture(t)
	directory, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f.executor.transport = newIsolatedCodexTransport(chatStartProjects{scheduledProjectOne: directory}, codex.New("codex"))

	if err := f.run(t.Context()); !errors.Is(err, drivers.ErrSubscription) {
		t.Fatalf("expected dedicated profile to require sign-in, got %v", err)
	}
	f.expect(t, occurrenceReview, taskPaused)
}

func (s *isolatedScheduledTestSession) Start(_ context.Context, admit func() (string, error)) error {
	if err := s.verify(); err != nil {
		return err
	}
	prompt, err := admit()
	s.prompt = prompt
	return err
}

func (s *isolatedScheduledTestSession) Events() <-chan drivers.Event { return s.stream }

func (s *isolatedScheduledTestSession) Interrupt(context.Context) error {
	s.stopped = true
	return nil
}

func (s *isolatedScheduledTestSession) Close(context.Context) error {
	s.closed = true
	return nil
}

func TestIsolatedCodexTransportProtectsScheduledDispatch(t *testing.T) {
	for _, scenario := range []string{"isolation rejected", "project replaced", "unknown project", "question", "approval", "completed"} {
		t.Run(scenario, func(t *testing.T) {
			f := newExecutorFixture(t)
			project, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			otherProject, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			projects := chatStartProjects{scheduledProjectOne: project}
			native := &isolatedScheduledTestSession{stream: make(chan drivers.Event, 1)}
			isolationErr := errors.New("fixture profile rejected")
			native.verify = func() error {
				switch scenario {
				case "isolation rejected":
					return isolationErr
				case "project replaced":
					projects[scheduledProjectOne] = otherProject
				}
				return nil
			}
			opens := 0
			f.executor.transport = isolatedCodexTransport{
				projects: projects,
				openSession: func(_ context.Context, directory string) (isolatedCodexSession, error) {
					if directory != project {
						t.Fatalf("opened unexpected project %q", directory)
					}
					opens++
					return native, nil
				},
			}
			switch scenario {
			case "unknown project":
				delete(projects, scheduledProjectOne)
			case "question":
				native.stream <- drivers.Event{Type: "approval.requested", Approval: &drivers.Approval{Kind: drivers.KindQuestion}}
			case "approval":
				native.stream <- drivers.Event{Type: "approval.requested"}
			case "completed":
				native.stream <- drivers.Event{Type: "turn.completed"}
			}

			err = f.run(t.Context())
			wantTaskState, wantOccurrence := taskPaused, occurrenceReview
			wantPrompt, wantClosed, wantStopped, wantOpens := "", true, true, 1
			var wantErr error
			switch scenario {
			case "isolation rejected":
				wantErr = isolationErr
			case "project replaced":
				wantErr = ErrUnavailable
			case "unknown project":
				wantErr = ErrNotFound
				wantClosed, wantStopped, wantOpens = false, false, 0
			case "question", "approval":
				wantPrompt = f.task.Prompt
			case "completed":
				wantTaskState, wantOccurrence = taskDraft, occurrenceFinished
				wantPrompt, wantStopped = f.task.Prompt, false
			}
			if !errors.Is(err, wantErr) {
				t.Fatalf("execution result = %v, want %v", err, wantErr)
			}
			f.expect(t, wantOccurrence, wantTaskState)
			if native.prompt != wantPrompt || native.closed != wantClosed || native.stopped != wantStopped || opens != wantOpens {
				t.Fatalf("unexpected dispatch or shutdown: prompt sent=%t closed=%t interrupted=%t opens=%d",
					native.prompt != "", native.closed, native.stopped, opens)
			}
		})
	}
}
