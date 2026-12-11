package session

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

type executorAuthorityFixture struct {
	allowed atomic.Bool
	stopped atomic.Bool
}

func (a *executorAuthorityFixture) attestReservation(_ string, _ scheduledTask, _ time.Time) (scheduledAttestation, error) {
	if !a.allowed.Load() || a.stopped.Load() {
		return scheduledAttestation{}, ErrUnavailable
	}
	return scheduledAttestation{owner: scheduledOwner, dispatchableFrom: scheduledTime(11, 13, 0)}, nil
}

func (a *executorAuthorityFixture) confirmOwnerStopped(_, owner string) error {
	if a.stopped.Load() && owner == scheduledOwner {
		return nil
	}
	return ErrUnavailable
}

type executorTurnFixture struct {
	stream        chan scheduledTurnEvent
	admitted      chan struct{}
	prompt        string
	interruptions int
	closes        int
	closeErr      error
	interruptErr  error
	denyGuard     bool
}

func (f *executorTurnFixture) start(_ context.Context, guard func() (string, error)) error {
	// Deliberately violate the transport contract in one test. The executor
	// must notice a reported start for which consent was never checked.
	if f.denyGuard {
		return nil
	}
	prompt, err := guard()
	if err != nil {
		return err
	}
	f.prompt = prompt
	close(f.admitted)
	return nil
}

func (f *executorTurnFixture) events() <-chan scheduledTurnEvent { return f.stream }

func (f *executorTurnFixture) interrupt(ctx context.Context) error {
	f.interruptions++
	return errors.Join(ctx.Err(), f.interruptErr)
}

func (f *executorTurnFixture) close(ctx context.Context) error {
	f.closes++
	return errors.Join(ctx.Err(), f.closeErr)
}

type executorTransportFixture struct {
	turn      *executorTurnFixture
	before    func(scheduledTurnScope)
	opens     int
	ambiguous bool
}

func (f *executorTransportFixture) open(_ context.Context, scope scheduledTurnScope) (scheduledTurnSession, error) {
	f.opens++
	if f.before != nil {
		f.before(scope)
	}
	if f.ambiguous {
		return nil, errors.New("fixture lost its open reply")
	}
	return f.turn, nil
}

type executorFixture struct {
	executor  scheduledExecutor
	authority *executorAuthorityFixture
	transport *executorTransportFixture
	turn      *executorTurnFixture
	task      scheduledTask
	at        time.Time
	clock     atomic.Int64
	checks    chan struct{}
}

func newExecutorFixture(t *testing.T) *executorFixture {
	t.Helper()
	f := &executorFixture{
		authority: &executorAuthorityFixture{},
		turn:      &executorTurnFixture{stream: make(chan scheduledTurnEvent, 2), admitted: make(chan struct{})},
		at:        scheduledTime(11, 13, 0),
		checks:    make(chan struct{}, 1),
	}
	f.transport = &executorTransportFixture{turn: f.turn}
	f.clock.Store(f.at.UnixNano())
	f.authority.allowed.Store(true)
	s := &scheduledTaskStore{home: t.TempDir(), authority: f.authority, now: func() time.Time {
		return time.Unix(0, f.clock.Load()).UTC()
	}}
	task, err := s.edit(scheduledTestEdit())
	if err != nil {
		t.Fatal(err)
	}
	f.task = task
	f.executor = scheduledExecutor{store: s, owner: scheduledOwner, transport: f.transport, withTimeout: context.WithTimeout}
	return f
}

func (f *executorFixture) run(ctx context.Context) error {
	return f.executor.execute(ctx, scheduledProjectOne, f.task.ID, f.task.Revision, f.at, f.checks)
}

func (f *executorFixture) expect(t *testing.T, status, taskState string) {
	t.Helper()
	state, err := f.executor.store.read(scheduledProjectOne)
	if err != nil {
		t.Fatal(err)
	}
	task, records := state.Tasks[f.task.ID], state.History[f.task.ID]
	if task.Status != taskState || len(records) != 1 || records[0].Status != status || records[0].TaskRevision != f.task.Revision {
		t.Fatalf("wanted task=%s, occurrence=%s, got task=%+v, history=%+v", taskState, status, task, records)
	}
}

func waitForExecutor[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(5 * time.Second):
		t.Fatal("executor did not reach the fixture checkpoint")
		var zero T
		return zero
	}
}

func TestScheduledExecutorCompletesOnceAfterDurableAdmission(t *testing.T) {
	f := newExecutorFixture(t)
	f.transport.before = func(scheduledTurnScope) { f.expect(t, occurrenceRunning, taskDraft) }
	var budgets []time.Duration
	f.executor.withTimeout = func(ctx context.Context, duration time.Duration) (context.Context, context.CancelFunc) {
		budgets = append(budgets, duration)
		return context.WithTimeout(ctx, duration)
	}
	f.turn.stream <- scheduledTurnFinished
	if err := f.run(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.expect(t, occurrenceFinished, taskDraft)
	if !slices.Equal(budgets, []time.Duration{15 * time.Minute, 5 * time.Second}) {
		t.Fatalf("unexpected turn or cleanup deadline: %v", budgets)
	}
	if f.turn.prompt != f.task.Prompt || f.transport.opens != 1 || f.turn.closes != 1 || f.turn.interruptions != 0 {
		t.Fatalf("unexpected transport state: %+v, %+v", f.transport, f.turn)
	}
	if err := f.run(t.Context()); !errors.Is(err, ErrBusy) || f.transport.opens != 1 {
		t.Fatalf("finished key was allowed to launch again: %v", err)
	}
}

func TestScheduledExecutorDenialBeforeDispatch(t *testing.T) {
	for _, phase := range []string{"before reservation", "after reservation", "after open", "guard omitted", "monitor stopped"} {
		t.Run(phase, func(t *testing.T) {
			f := newExecutorFixture(t)
			wantOpens := 1
			switch phase {
			case "before reservation":
				wantOpens = 0
				f.authority.allowed.Store(false)
			case "after reservation":
				wantOpens = 0
				underlying := f.executor.store
				underlying.authority = &allowOnceExecutorAuthority{base: f.authority}
			case "after open":
				f.transport.before = func(scheduledTurnScope) { f.authority.allowed.Store(false) }
			case "guard omitted":
				f.turn.denyGuard = true
			case "monitor stopped":
				wantOpens = 0
				close(f.checks)
			}
			if err := f.run(t.Context()); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("expected denial: %v", err)
			}
			f.expect(t, occurrenceReview, taskPaused)
			if f.turn.prompt != "" || f.transport.opens != wantOpens || f.turn.closes != wantOpens {
				t.Fatalf("denial exposed prompt or skipped cleanup: %+v, %+v", f.transport, f.turn)
			}
		})
	}
}

type allowOnceExecutorAuthority struct {
	base  *executorAuthorityFixture
	calls int
}

func (a *allowOnceExecutorAuthority) attestReservation(projectID string, task scheduledTask, at time.Time) (scheduledAttestation, error) {
	a.calls++
	if a.calls > 1 {
		return scheduledAttestation{}, ErrUnavailable
	}
	return a.base.attestReservation(projectID, task, at)
}

func (a *allowOnceExecutorAuthority) confirmOwnerStopped(projectID, owner string) error {
	return a.base.confirmOwnerStopped(projectID, owner)
}

func TestScheduledExecutorStopsOnHumanIntervention(t *testing.T) {
	for _, row := range []struct {
		name       string
		event      scheduledTurnEvent
		closeErr   error
		wantStatus string
	}{
		{"question", scheduledTurnQuestion, nil, occurrenceReview},
		{"approval", scheduledTurnApproval, nil, occurrenceReview},
		{"unconfirmed cleanup", scheduledTurnApproval, errors.New("fixture lost close acknowledgement"), occurrenceUncertain},
	} {
		t.Run(row.name, func(t *testing.T) {
			f := newExecutorFixture(t)
			f.turn.closeErr = row.closeErr
			f.turn.stream <- row.event
			f.turn.stream <- scheduledTurnFinished
			if err := f.run(t.Context()); !errors.Is(err, row.closeErr) {
				t.Fatalf("cleanup: %v", err)
			}
			f.expect(t, row.wantStatus, taskPaused)
			if f.transport.opens != 1 || f.turn.interruptions != 1 || f.turn.closes != 1 || len(f.turn.stream) != 1 {
				t.Fatalf("continued after user intervention: %+v, %+v", f.transport, f.turn)
			}
			if err := f.run(t.Context()); !errors.Is(err, ErrBusy) || f.transport.opens != 1 {
				t.Fatalf("slot was retried: %v", err)
			}
		})
	}
}

func TestScheduledExecutorRevalidatesRunningTurnAndStopsAtDeadline(t *testing.T) {
	for _, action := range []string{"revoke", "edit", "cancel task", "deadline", "cancel caller"} {
		t.Run(action, func(t *testing.T) {
			f := newExecutorFixture(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			result := make(chan error, 1)
			go func() { result <- f.run(ctx) }()
			waitForExecutor(t, f.turn.admitted)
			f.expect(t, occurrenceRunning, taskDraft)
			if err := f.executor.execute(ctx, scheduledProjectOne, f.task.ID, f.task.Revision, f.at, make(chan struct{})); !errors.Is(err, ErrBusy) {
				t.Fatalf("duplicate dispatch passed while a turn was live: %v", err)
			}
			wantStatus, wantState, wantErr := occurrenceReview, taskPaused, ErrUnavailable
			switch action {
			case "revoke":
				f.authority.allowed.Store(false)
			case "edit":
				edit := scheduledTestEdit()
				edit.ID, edit.Revision, edit.Prompt = f.task.ID, f.task.Revision, "new revision"
				if _, err := f.executor.store.edit(edit); err != nil {
					t.Fatal(err)
				}
			case "cancel task":
				if _, err := f.executor.store.edit(scheduledTaskEdit{ProjectID: scheduledProjectOne, ID: f.task.ID, Revision: f.task.Revision, Action: "cancel"}); err != nil {
					t.Fatal(err)
				}
				wantState = taskCancelled
			case "deadline":
				f.clock.Add(int64(scheduledTurnLimit))
				wantStatus, wantState, wantErr = occurrenceExpired, taskDraft, context.DeadlineExceeded
			case "cancel caller":
				cancel()
				wantErr = context.Canceled
			}
			f.checks <- struct{}{}
			if err := waitForExecutor(t, result); !errors.Is(err, wantErr) {
				t.Fatalf("unexpected stop: %v", err)
			}
			f.expect(t, wantStatus, wantState)
			if f.turn.interruptions != 1 || f.turn.closes != 1 {
				t.Fatalf("cleanup did not complete: %+v", f.turn)
			}
		})
	}
}

func TestScheduledExecutorUnconfirmedOpenAndConfirmedRestartRecovery(t *testing.T) {
	t.Run("open reply lost", func(t *testing.T) {
		f := newExecutorFixture(t)
		f.transport.ambiguous = true
		if err := f.run(t.Context()); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("unknown start was reported as safe: %v", err)
		}
		f.expect(t, occurrenceUncertain, taskPaused)
		if err := f.run(t.Context()); !errors.Is(err, ErrBusy) || f.transport.opens != 1 {
			t.Fatalf("ambiguous slot was retried: %v", err)
		}
	})
	for _, running := range []bool{false, true} {
		name := "reserved"
		if running {
			name = "running"
		}
		t.Run(name, func(t *testing.T) {
			f := newExecutorFixture(t)
			s := f.executor.store
			if _, err := s.reserve(scheduledProjectOne, f.task.ID, f.task.Revision, f.at); err != nil {
				t.Fatal(err)
			}
			if running {
				if err := s.changeOccurrence(scheduledProjectOne, f.task.ID, f.at, scheduledOwner, occurrenceRunning); err != nil {
					t.Fatal(err)
				}
			}
			s = &scheduledTaskStore{home: s.home, now: s.now, authority: f.authority}
			f.executor.store = s
			if err := s.recoverUnfinished(scheduledProjectOne, scheduledOwner); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("live owner was recovered: %v", err)
			}
			if err := f.run(t.Context()); !errors.Is(err, ErrBusy) || f.transport.opens != 0 {
				t.Fatalf("active key launched twice: %v", err)
			}
			f.authority.stopped.Store(true)
			if err := s.recoverUnfinished(scheduledProjectOne, scheduledOwner); err != nil {
				t.Fatal(err)
			}
			f.expect(t, occurrenceUncertain, taskPaused)
			if err := f.run(t.Context()); !errors.Is(err, ErrBusy) || f.transport.opens != 0 {
				t.Fatalf("recovered key was retried: %v", err)
			}
		})
	}
}

type revokingExecutorAuthority struct {
	*executorAuthorityFixture
	atCall      int
	calls       int
	checks      chan<- struct{}
	afterRevoke func()
}

func (a *revokingExecutorAuthority) attestReservation(projectID string, task scheduledTask, at time.Time) (scheduledAttestation, error) {
	a.calls++
	attestation, err := a.executorAuthorityFixture.attestReservation(projectID, task, at)
	if a.calls == a.atCall {
		// Revoke after obtaining the formerly positive result, but before
		// returning from the authority. The executor must notice the signal.
		a.allowed.Store(false)
		if a.afterRevoke != nil {
			a.afterRevoke()
		}
		a.checks <- struct{}{}
	}
	return attestation, err
}

func TestScheduledExecutorFailsClosedOnCheckpointDuringAttestation(t *testing.T) {
	for _, row := range []struct {
		name     string
		atCall   int
		admitted bool
	}{
		{"before dispatch", 4, false},
		{"while waiting", 5, true},
	} {
		t.Run(row.name, func(t *testing.T) {
			f := newExecutorFixture(t)
			f.executor.store.authority = &revokingExecutorAuthority{executorAuthorityFixture: f.authority, atCall: row.atCall, checks: f.checks}
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			if err := f.run(ctx); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("checkpoint during attestation was lost: %v", err)
			}
			f.expect(t, occurrenceReview, taskPaused)
			if (f.turn.prompt != "") != row.admitted || f.turn.interruptions != 1 || f.turn.closes != 1 {
				t.Fatalf("stale authorization was admitted or cleanup was missed: %+v", f.turn)
			}
		})
	}
}

func TestScheduledExecutorPreservesCancellationDuringAttestation(t *testing.T) {
	f := newExecutorFixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f.executor.store.authority = &revokingExecutorAuthority{
		executorAuthorityFixture: f.authority,
		atCall:                   5,
		checks:                   f.checks,
		afterRevoke:              cancel,
	}
	if err := f.run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation was lost during attestation: %v", err)
	}
	f.expect(t, occurrenceReview, taskPaused)
}

func TestScheduledExecutorCanCloseAfterInterruptBudgetExhausted(t *testing.T) {
	f := newExecutorFixture(t)
	f.turn.stream <- scheduledTurnQuestion
	f.executor.withTimeout = func(parent context.Context, duration time.Duration) (context.Context, context.CancelFunc) {
		if duration == scheduledInterruptLimit {
			return context.WithDeadline(parent, time.Now().Add(-time.Second))
		}
		return context.WithTimeout(parent, duration)
	}
	if err := f.run(t.Context()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected unacknowledged interruption: %v", err)
	}
	f.expect(t, occurrenceReview, taskPaused)
	if f.turn.closeErr != nil || f.turn.closes != 1 {
		t.Fatalf("close was not allowed to finish: %+v", f.turn)
	}
}
