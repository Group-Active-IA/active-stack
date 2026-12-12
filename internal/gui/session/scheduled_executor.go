package session

import (
	"context"
	"errors"
	"time"
)

const (
	scheduledTurnLimit      = 15 * time.Minute
	scheduledStopLimit      = 5 * time.Second
	scheduledInterruptLimit = 2 * time.Second
)

var errScheduledTurnNotOpened = errors.New("scheduled turn session was not opened")

type scheduledTurnEvent uint8

const (
	scheduledTurnFinished scheduledTurnEvent = iota + 1
	scheduledTurnFailed
	scheduledTurnQuestion
	scheduledTurnApproval
)

type scheduledTurnScope struct {
	projectID string
	taskID    string
	revision  uint64
	at        time.Time
	owner     string
}

type scheduledTurnTransport interface {
	// Open prepares a confined handle without dispatching the prompt. If it
	// fails after creating a handle, it must return the handle for cleanup.
	open(context.Context, scheduledTurnScope) (scheduledTurnSession, error)
}

type scheduledTurnSession interface {
	// Start must synchronously invoke the guard once immediately before
	// admitting the only turn. The guard supplies its prompt after consent
	// is revalidated. Start
	// and all transport methods must obey context cancellation. A nil
	// result means the turn was admitted, independent of its eventual result.
	start(context.Context, func() (string, error)) error
	events() <-chan scheduledTurnEvent
	interrupt(context.Context) error
	// Close returns nil only after confirming the turn and its session stopped.
	close(context.Context) error
}

// scheduledExecutor drives one explicitly invoked occurrence. A caller must
// supply both a deadline source and a dedicated stream of authorization checks
// for the lifetime of that occurrence. The panel does not construct it.
type scheduledExecutor struct {
	store       *scheduledTaskStore
	owner       string
	transport   scheduledTurnTransport
	withTimeout func(context.Context, time.Duration) (context.Context, context.CancelFunc)
}

func (e scheduledExecutor) execute(ctx context.Context, projectID, taskID string, revision uint64, at time.Time, checks <-chan struct{}) error {
	if e.store == nil || e.store.authority == nil || !historyID(e.owner) ||
		e.transport == nil || e.withTimeout == nil || checks == nil {
		return ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	record, err := e.store.reserveForExecution(projectID, taskID, revision, at, e.owner)
	if err != nil {
		return err
	}
	if record.Status == occurrenceReview {
		return ErrUnavailable
	}
	if record.Status != occurrenceReserved {
		return nil
	}
	scope := scheduledTurnScope{projectID: projectID, taskID: taskID, revision: revision, at: at, owner: e.owner}
	turnCtx, cancel := e.withTimeout(ctx, scheduledTurnLimit)
	defer cancel()
	deadline := e.store.now().Add(scheduledTurnLimit)
	guardTime := func() error {
		if !e.store.now().Before(deadline) {
			return context.DeadlineExceeded
		}
		return turnCtx.Err()
	}
	if err := guardTime(); err != nil {
		return e.finish(scope, scheduledStopStatus(err), err)
	}
	// Publish running before the first transport operation so a lost reply or
	// stopped process cannot allow the same scheduled key to launch twice.
	if err := e.store.changeOccurrence(projectID, taskID, at, e.owner, occurrenceRunning); err != nil {
		return e.finish(scope, occurrenceReview, err)
	}
	guard := func() (scheduledTask, error) {
		if err := guardTime(); err != nil {
			return scheduledTask{}, err
		}
		select {
		case _, monitoring := <-checks:
			if !monitoring {
				return scheduledTask{}, ErrUnavailable
			}
		default:
		}
		state, err := e.store.read(scope.projectID)
		if err != nil {
			return scheduledTask{}, err
		}
		task, found := state.Tasks[scope.taskID]
		if !found || task.Status != taskDraft || task.Revision != scope.revision {
			return scheduledTask{}, ErrUnavailable
		}
		for _, row := range state.History[scope.taskID] {
			if row.ScheduledAt.Equal(scope.at) && row.TaskRevision == scope.revision &&
				row.Status == occurrenceRunning && row.Owner == scope.owner {
				if err := e.store.revalidateExecution(scope.projectID, task, scope.at, scope.owner); err != nil {
					return scheduledTask{}, err
				}
				// A checkpoint arriving during attestation could invalidate
				// that attestation. Stop without granting or reusing it.
				select {
				case <-checks:
					if err := guardTime(); err != nil {
						return scheduledTask{}, err
					}
					return scheduledTask{}, ErrUnavailable
				default:
					return task, guardTime()
				}
			}
		}
		return scheduledTask{}, ErrUnavailable
	}

	if _, err := guard(); err != nil {
		return e.finish(scope, scheduledStopStatus(err), err)
	}
	connection, err := e.transport.open(turnCtx, scope)
	if connection == nil {
		if errors.Is(err, errScheduledTurnNotOpened) {
			return e.finish(scope, scheduledStopStatus(err), err)
		}
		// The outcome of a transport call without a handle cannot be confirmed.
		return e.finish(scope, occurrenceUncertain, errors.Join(err, ErrUnavailable))
	}
	if err != nil {
		return e.stop(ctx, scope, connection, scheduledStopStatus(err), true, err)
	}
	called := false
	var guardErr error
	startErr := connection.start(turnCtx, func() (string, error) {
		if called {
			guardErr = ErrBusy
			return "", guardErr
		}
		called = true
		task, err := guard()
		guardErr = err
		if err != nil {
			return "", err
		}
		return task.Prompt, nil
	})
	if !called && startErr == nil {
		guardErr = ErrUnavailable
	}
	if guardErr != nil {
		startErr = guardErr
	}
	if startErr != nil {
		return e.stop(ctx, scope, connection, scheduledStopStatus(startErr), true, startErr)
	}
	return e.await(ctx, turnCtx, scope, connection, checks, func() error {
		_, err := guard()
		return err
	})
}

func scheduledStopStatus(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return occurrenceExpired
	}
	return occurrenceReview
}

func (e scheduledExecutor) await(parent, turnCtx context.Context, scope scheduledTurnScope, session scheduledTurnSession, checks <-chan struct{}, guard func() error) error {
	events := session.events()
	if events == nil {
		return e.stop(parent, scope, session, occurrenceUncertain, true, ErrUnavailable)
	}
	for {
		if err := guard(); err != nil {
			return e.stop(parent, scope, session, scheduledStopStatus(err), true, err)
		}
		select {
		case <-turnCtx.Done():
			err := turnCtx.Err()
			return e.stop(parent, scope, session, scheduledStopStatus(err), true, err)
		case _, monitoring := <-checks:
			if !monitoring {
				return e.stop(parent, scope, session, occurrenceReview, true, ErrUnavailable)
			}
		case event, observed := <-events:
			if !observed {
				if err := turnCtx.Err(); err != nil {
					return e.stop(parent, scope, session, scheduledStopStatus(err), true, err)
				}
				return e.stop(parent, scope, session, occurrenceUncertain, true, ErrUnavailable)
			}
			if err := guard(); err != nil {
				return e.stop(parent, scope, session, scheduledStopStatus(err), true, err)
			}
			switch event {
			case scheduledTurnFinished:
				return e.stop(parent, scope, session, occurrenceFinished, false, nil)
			case scheduledTurnFailed:
				return e.stop(parent, scope, session, occurrenceReview, false, nil)
			case scheduledTurnQuestion, scheduledTurnApproval:
				return e.stop(parent, scope, session, occurrenceReview, true, nil)
			default:
				return e.stop(parent, scope, session, occurrenceUncertain, true, ErrUnavailable)
			}
		}
	}
}

func (e scheduledExecutor) stop(parent context.Context, scope scheduledTurnScope, session scheduledTurnSession, status string, interrupt bool, cause error) error {
	cleanup, cancel := e.withTimeout(context.WithoutCancel(parent), scheduledStopLimit)
	defer cancel()
	if interrupt {
		// Keep time for Close even if the interrupt never acknowledges.
		interruptCtx, stopInterrupt := e.withTimeout(cleanup, scheduledInterruptLimit)
		cause = errors.Join(cause, session.interrupt(interruptCtx))
		stopInterrupt()
	}
	if err := session.close(cleanup); err != nil {
		return e.finish(scope, occurrenceUncertain, errors.Join(cause, err))
	}
	return e.finish(scope, status, cause)
}

func (e scheduledExecutor) finish(scope scheduledTurnScope, status string, err error) error {
	return errors.Join(err, e.store.changeOccurrence(scope.projectID, scope.taskID, scope.at, scope.owner, status))
}
