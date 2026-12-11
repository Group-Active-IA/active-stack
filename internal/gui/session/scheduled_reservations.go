package session

import "time"

// The future service must attest explicit activation of this revision and its
// current confined execution context. The owner is an identifier unique to that
// service instance and cannot be reissued once ownership has stopped. No
// implementation is installed in the panel.
type scheduledExecutionAuthority interface {
	attestReservation(projectID string, task scheduledTask, scheduledAt time.Time) (scheduledAttestation, error)
	confirmOwnerStopped(projectID, owner string) error
}

type scheduledAttestation struct {
	owner string
	// Earliest dispatchable instant in this uninterrupted service window.
	// Slots from before it are retained as expired, including after restart.
	dispatchableFrom time.Time
}

func (a scheduledAttestation) valid(now time.Time) bool {
	return historyID(a.owner) && !a.dispatchableFrom.IsZero() &&
		a.dispatchableFrom.Location() == time.UTC && !a.dispatchableFrom.After(now)
}

func canonicalScheduledUTC(at time.Time) bool {
	return at.Location() == time.UTC && at.Year() >= 1 && at.Year() <= 9999 && at.Nanosecond() == 0 && !at.IsZero()
}

func scheduledOccurrenceStatus(status string) bool {
	switch status {
	case occurrenceReserved, occurrenceRunning, occurrenceUncertain, occurrenceFinished, occurrenceSkipped, occurrenceExpired, occurrenceReview:
		return true
	default:
		return false
	}
}

func blocksScheduledReservation(status string) bool {
	return status == occurrenceReserved || status == occurrenceRunning || status == occurrenceUncertain
}

func (task scheduledTask) acceptsOccurrence(at time.Time) bool {
	if !canonicalScheduledUTC(at) {
		return false
	}
	rule, err := parseCalendarRule(task.Frequency, task.Date, task.Time, task.Zone)
	if err != nil {
		return false
	}
	local := at.In(rule.zone)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
	if day.Before(rule.firstDay) || (rule.interval == 0 && !day.Equal(rule.firstDay)) ||
		(rule.interval == 7 && day.Weekday() != rule.firstDay.Weekday()) {
		return false
	}
	wall := day.Add(time.Duration(rule.hour)*time.Hour + time.Duration(rule.minute)*time.Minute)
	first := firstCalendarInstant(wall, rule.zone)
	return first != nil && first.Equal(at)
}

// reserve publishes the key and the active slot in one transaction. Only a
// successful result with status reserved can advance to a running occurrence.
// In particular, replaying a committed key never yields another lease.
func (s *scheduledTaskStore) reserve(projectID, taskID string, revision uint64, at time.Time) (scheduledOccurrenceRecord, error) {
	return s.reserveForExecution(projectID, taskID, revision, at, "")
}

func (s *scheduledTaskStore) reserveForExecution(projectID, taskID string, revision uint64, at time.Time, executorOwner string) (scheduledOccurrenceRecord, error) {
	if s.authority == nil {
		return scheduledOccurrenceRecord{}, ErrUnavailable
	}
	if !historyID(taskID) || revision == 0 || !canonicalScheduledUTC(at) ||
		(executorOwner != "" && !historyID(executorOwner)) {
		return scheduledOccurrenceRecord{}, ErrInvalid
	}
	var result scheduledOccurrenceRecord
	err := s.amend(projectID, func(state *scheduledState) (bool, error) {
		task, exists := state.Tasks[taskID]
		if !exists {
			return false, ErrNotFound
		}
		if task.Revision != revision || task.Status != taskDraft {
			return false, ErrBusy
		}
		now := s.now().UTC()
		if !task.acceptsOccurrence(at) || at.After(now) {
			return false, ErrInvalid
		}
		status := occurrenceReserved
		for _, record := range state.History[taskID] {
			if record.ScheduledAt.Equal(at) {
				return false, ErrBusy
			}
			if blocksScheduledReservation(record.Status) {
				status = occurrenceSkipped
			}
		}
		attestation, err := s.authority.attestReservation(projectID, task, at)
		if err != nil || !attestation.valid(now) || (executorOwner != "" && attestation.owner != executorOwner) {
			if executorOwner == "" {
				return false, ErrUnavailable
			}
			if err := pauseScheduledAfterIncidence(state, task); err != nil {
				return false, err
			}
			attestation.owner, status = executorOwner, occurrenceReview
		} else if at.Before(attestation.dispatchableFrom) {
			status = occurrenceExpired
		}
		result = scheduledOccurrenceRecord{
			scheduledOccurrence: scheduledOccurrence{ScheduledAt: at, Status: status, UpdatedAt: now},
			TaskRevision:        revision,
			Owner:               attestation.owner,
		}
		state.History[taskID] = append(state.History[taskID], result)
		return true, nil
	})
	if err != nil {
		return scheduledOccurrenceRecord{}, err
	}
	return result, nil
}

// changeOccurrence rechecks the same revision and attestation before marking
// a reserved slot running. Finalizing a known running slot remains possible
// after an edit, pause, or cancellation so its actual outcome can be retained.
func (s *scheduledTaskStore) changeOccurrence(projectID, taskID string, at time.Time, owner, status string) error {
	if s.authority == nil {
		return ErrUnavailable
	}
	if !historyID(taskID) || !historyID(owner) || !canonicalScheduledUTC(at) ||
		!scheduledOccurrenceStatus(status) || status == occurrenceReserved {
		return ErrInvalid
	}
	return s.amend(projectID, func(state *scheduledState) (bool, error) {
		task, exists := state.Tasks[taskID]
		if !exists {
			return false, ErrNotFound
		}
		for i := range state.History[taskID] {
			record := &state.History[taskID][i]
			if !record.ScheduledAt.Equal(at) {
				continue
			}
			if record.Owner != owner {
				return false, ErrBusy
			}
			if record.Status == status && status != occurrenceRunning {
				return false, nil
			}
			switch record.Status {
			case occurrenceReserved:
				switch status {
				case occurrenceRunning:
					if task.Status != taskDraft || task.Revision != record.TaskRevision {
						return false, ErrBusy
					}
					if err := s.revalidateExecution(projectID, task, at, owner); err != nil {
						return false, err
					}
				case occurrenceUncertain, occurrenceSkipped, occurrenceExpired, occurrenceReview:
				default:
					return false, ErrBusy
				}
			case occurrenceRunning:
				switch status {
				case occurrenceUncertain, occurrenceFinished, occurrenceExpired, occurrenceReview:
				default:
					return false, ErrBusy
				}
			default:
				return false, ErrBusy
			}
			if status == occurrenceUncertain || status == occurrenceReview {
				if err := pauseScheduledAfterIncidence(state, task); err != nil {
					return false, err
				}
			}
			record.Status, record.UpdatedAt = status, s.now().UTC()
			return true, nil
		}
		return false, ErrNotFound
	})
}

// revalidateExecution requires a current attestation scoped to the exact task,
// revision, slot, owner, and active service window.
func (s *scheduledTaskStore) revalidateExecution(projectID string, task scheduledTask, at time.Time, owner string) error {
	attestation, err := s.authority.attestReservation(projectID, task, at)
	if err != nil || !attestation.valid(s.now()) || attestation.owner != owner || at.Before(attestation.dispatchableFrom) {
		return ErrUnavailable
	}
	return nil
}

// Recover only the established former owner's unfinished reservations. A live
// service sharing this profile is not a restart and must not be invalidated.
func (s *scheduledTaskStore) recoverUnfinished(projectID, formerOwner string) error {
	if s.authority == nil {
		return ErrUnavailable
	}
	if !historyID(formerOwner) {
		return ErrInvalid
	}
	return s.amend(projectID, func(state *scheduledState) (bool, error) {
		if err := s.authority.confirmOwnerStopped(projectID, formerOwner); err != nil {
			return false, ErrUnavailable
		}
		changed := false
		for id, records := range state.History {
			for i := range records {
				record := &records[i]
				if record.Owner != formerOwner || (record.Status != occurrenceReserved && record.Status != occurrenceRunning) {
					continue
				}
				if err := pauseScheduledAfterIncidence(state, state.Tasks[id]); err != nil {
					return false, err
				}
				record.Status, record.UpdatedAt = occurrenceUncertain, s.now().UTC()
				changed = true
			}
		}
		return changed, nil
	})
}

func pauseScheduledAfterIncidence(state *scheduledState, task scheduledTask) error {
	if task.Status != taskDraft {
		return nil
	}
	if task.Revision == maxScheduledRevision {
		return ErrUnavailable
	}
	task.Status, task.Revision = taskPaused, task.Revision+1
	state.Tasks[task.ID] = task
	return nil
}
