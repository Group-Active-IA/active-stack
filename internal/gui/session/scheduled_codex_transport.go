package session

import (
	"context"
	"errors"
	"os"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/drivers/codex"
)

type isolatedCodexSession interface {
	Start(context.Context, func() (string, error)) error
	Events() <-chan drivers.Event
	Interrupt(context.Context) error
	Close(context.Context) error
}

type isolatedCodexTransport struct {
	projects    projectResolver
	openSession func(context.Context, string) (isolatedCodexSession, error)
}

func newIsolatedCodexTransport(projects projectResolver, driver codex.Driver) isolatedCodexTransport {
	return isolatedCodexTransport{
		projects: projects,
		openSession: func(ctx context.Context, directory string) (isolatedCodexSession, error) {
			native, err := driver.OpenIsolatedScheduled(ctx, directory)
			if native == nil {
				return nil, err
			}
			return native, err
		},
	}
}

func (t isolatedCodexTransport) open(ctx context.Context, scope scheduledTurnScope) (scheduledTurnSession, error) {
	directory, info, err := t.project(scope.projectID)
	if err != nil {
		return nil, errors.Join(errScheduledTurnNotOpened, err)
	}
	native, err := t.openSession(ctx, directory)
	if native == nil {
		return nil, errors.Join(errScheduledTurnNotOpened, ErrUnavailable, err)
	}
	turn := &isolatedCodexTurn{
		native:   native,
		outcomes: make(chan scheduledTurnEvent, 1),
		validateProject: func() error {
			currentDirectory, current, err := t.project(scope.projectID)
			if err != nil || currentDirectory != directory || !os.SameFile(info, current) {
				return ErrUnavailable
			}
			return nil
		},
	}
	if err == nil {
		go turn.readOutcome(ctx)
	}
	return turn, err
}

func (t isolatedCodexTransport) project(id string) (string, os.FileInfo, error) {
	if t.projects == nil || t.openSession == nil {
		return "", nil, ErrUnavailable
	}
	root, err := t.projects.OpenProject(id)
	if err != nil {
		return "", nil, ErrNotFound
	}
	defer root.Close()
	directory, err := canonicalCodexProject(root)
	if err != nil {
		return "", nil, err
	}
	info, err := root.Stat(".")
	return directory, info, err
}

type isolatedCodexTurn struct {
	native          isolatedCodexSession
	outcomes        chan scheduledTurnEvent
	validateProject func() error
}

func (t *isolatedCodexTurn) start(ctx context.Context, admit func() (string, error)) error {
	return t.native.Start(ctx, func() (string, error) {
		if err := t.validateProject(); err != nil {
			return "", err
		}
		return admit()
	})
}

func (t *isolatedCodexTurn) readOutcome(ctx context.Context) {
	defer close(t.outcomes)
	events := t.native.Events()
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-events:
			if !ok {
				return
			}
			switch event.Type {
			case "turn.completed":
				t.outcomes <- scheduledTurnFinished
			case "turn.failed", "turn.cancelled":
				t.outcomes <- scheduledTurnFailed
			case "approval.requested":
				if event.Approval != nil && event.Approval.Kind == drivers.KindQuestion {
					t.outcomes <- scheduledTurnQuestion
				} else {
					t.outcomes <- scheduledTurnApproval
				}
			default:
				continue
			}
			return
		}
	}
}

func (t *isolatedCodexTurn) events() <-chan scheduledTurnEvent { return t.outcomes }

func (t *isolatedCodexTurn) interrupt(ctx context.Context) error { return t.native.Interrupt(ctx) }

func (t *isolatedCodexTurn) close(ctx context.Context) error { return t.native.Close(ctx) }
