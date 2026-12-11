package session

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"sort"
	"strings"
	"time"
)

const (
	scheduledStateFile   = "state.json"
	scheduledLockFile    = "state.lock"
	scheduledSchema      = 1
	maxScheduledState    = 8 << 20
	maxScheduledTitle    = 200
	maxScheduledPrompt   = 16 << 10
	maxScheduledRevision = 1<<53 - 1
	taskDraft            = "draft"
	taskPaused           = "paused"
	taskCancelled        = "cancelled"
	occurrenceReserved   = "reserved"
	occurrenceRunning    = "running"
	occurrenceUncertain  = "uncertain"
	occurrenceFinished   = "finished"
	occurrenceSkipped    = "skipped"
	occurrenceExpired    = "expired"
	occurrenceReview     = "review"
)

type scheduledTask struct {
	ID       string `json:"id"`
	Revision uint64 `json:"revision"`
	Status   string `json:"status"`
	scheduledTaskFields
}

type scheduledTaskFields struct {
	Title     string `json:"title"`
	Prompt    string `json:"prompt"`
	Frequency string `json:"frequency"`
	Date      string `json:"date"`
	Time      string `json:"time"`
	Zone      string `json:"zone"`
}

type scheduledOccurrence struct {
	ScheduledAt time.Time `json:"scheduledAt"`
	Status      string    `json:"status"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type scheduledOccurrenceRecord struct {
	scheduledOccurrence
	TaskRevision uint64 `json:"taskRevision"`
	Owner        string `json:"owner"`
}

type scheduledState struct {
	SchemaVersion int                                    `json:"schemaVersion"`
	Tasks         map[string]scheduledTask               `json:"tasks"`
	History       map[string][]scheduledOccurrenceRecord `json:"history"`
}

type scheduledTaskStore struct {
	home      string
	now       func() time.Time
	authority scheduledExecutionAuthority
}

func newScheduledTaskStore(home string) *scheduledTaskStore {
	return &scheduledTaskStore{home: home, now: time.Now}
}

func emptyScheduledState() scheduledState {
	return scheduledState{
		SchemaVersion: scheduledSchema,
		Tasks:         make(map[string]scheduledTask),
		History:       make(map[string][]scheduledOccurrenceRecord),
	}
}

func (s *scheduledTaskStore) read(projectID string) (scheduledState, error) {
	root, err := guiProjectProfileRoot(s.home, "scheduled-tasks", projectID, false)
	if errors.Is(err, os.ErrNotExist) {
		return emptyScheduledState(), nil
	}
	if err != nil {
		return scheduledState{}, err
	}
	defer root.Close()
	return loadScheduledState(root)
}

func (s *scheduledTaskStore) amend(projectID string, mutate func(*scheduledState) (bool, error)) error {
	root, err := guiProjectProfileRoot(s.home, "scheduled-tasks", projectID, true)
	if err != nil {
		return err
	}
	defer root.Close()
	lock, err := openScheduledLock(root)
	if err != nil {
		return err
	}
	defer lock.Close()
	state, err := loadScheduledState(root)
	if err != nil {
		return err
	}
	changed, err := mutate(&state)
	if err != nil || !changed {
		return err
	}
	return storeScheduledState(root, state)
}

func openScheduledLock(root *os.Root) (*os.File, error) {
	if info, err := root.Lstat(scheduledLockFile); err == nil && !info.Mode().IsRegular() {
		return nil, ErrUnavailable
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	file, err := root.OpenFile(scheduledLockFile, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	// Keep this inode stable for processes already waiting on it.
	info, statErr := file.Stat()
	current, pathErr := root.Lstat(scheduledLockFile)
	if statErr != nil || pathErr != nil || !info.Mode().IsRegular() || !os.SameFile(info, current) {
		file.Close()
		return nil, ErrUnavailable
	}
	if err := lockScheduledState(file); err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}

func loadScheduledState(root *os.Root) (scheduledState, error) {
	info, err := root.Lstat(scheduledStateFile)
	if errors.Is(err, os.ErrNotExist) {
		return emptyScheduledState(), nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxScheduledState {
		return scheduledState{}, ErrUnavailable
	}
	file, err := root.Open(scheduledStateFile)
	if err != nil {
		return scheduledState{}, err
	}
	defer file.Close()
	// A concurrent atomic publication can replace the regular file between
	// Lstat and Open. Either regular snapshot is valid for a read.
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || opened.Size() > maxScheduledState {
		return scheduledState{}, ErrUnavailable
	}
	raw, err := io.ReadAll(io.LimitReader(file, maxScheduledState+1))
	if err != nil {
		return scheduledState{}, err
	}
	var state scheduledState
	if len(raw) > maxScheduledState || json.Unmarshal(raw, &state) != nil || !state.valid() {
		return scheduledState{}, ErrUnavailable
	}
	return state, nil
}

func (s scheduledState) valid() bool {
	if s.SchemaVersion != scheduledSchema || s.Tasks == nil || s.History == nil {
		return false
	}
	for id, task := range s.Tasks {
		if !historyID(id) || task.ID != id || task.Revision == 0 || task.Revision > maxScheduledRevision ||
			(task.Status != taskDraft && task.Status != taskPaused && task.Status != taskCancelled) {
			return false
		}
	}
	for id, records := range s.History {
		task, ok := s.Tasks[id]
		if !ok {
			return false
		}
		seen := make(map[time.Time]bool, len(records))
		blocked := false
		for _, record := range records {
			at := record.ScheduledAt
			if !canonicalScheduledUTC(at) || !canonicalScheduledUTC(record.UpdatedAt.Truncate(time.Second)) ||
				!scheduledOccurrenceStatus(record.Status) || record.TaskRevision == 0 || record.TaskRevision > task.Revision ||
				!historyID(record.Owner) || seen[at] || (blocked && blocksScheduledReservation(record.Status)) {
				return false
			}
			seen[at] = true
			blocked = blocked || blocksScheduledReservation(record.Status)
		}
	}
	return true
}

func storeScheduledState(root *os.Root, state scheduledState) error {
	raw, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if len(raw) > maxScheduledState {
		return ErrUnavailable
	}
	var suffix [16]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return err
	}
	stage := ".state-" + hex.EncodeToString(suffix[:]) + ".tmp"
	f, err := root.OpenFile(stage, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer root.Remove(stage)
	_, err = f.Write(raw)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := root.Rename(stage, scheduledStateFile); err != nil {
		return err
	}
	return syncScheduledStateDir(root)
}

type scheduledTaskEdit struct {
	ProjectID string `json:"projectId"`
	Action    string `json:"action"`
	ID        string `json:"id"`
	Revision  uint64 `json:"revision"`
	RequestID string `json:"requestId"`
	scheduledTaskFields
}

func (e scheduledTaskEdit) valid() bool {
	if e.ID == "" {
		if e.Action != "save" || e.Revision != 0 || (e.RequestID != "" && !historyID(e.RequestID)) {
			return false
		}
	} else if !historyID(e.ID) || e.Revision == 0 || e.Revision > maxScheduledRevision || e.RequestID != "" {
		return false
	}
	if e.Action == "pause" || e.Action == "cancel" {
		return e.scheduledTaskFields == (scheduledTaskFields{})
	}
	if e.Action != "save" || strings.TrimSpace(e.Title) == "" || len(e.Title) > maxScheduledTitle ||
		strings.TrimSpace(e.Prompt) == "" || len(e.Prompt) > maxScheduledPrompt {
		return false
	}
	_, err := parseCalendarRule(e.Frequency, e.Date, e.Time, e.Zone)
	return err == nil
}

func (s *scheduledTaskStore) edit(e scheduledTaskEdit) (scheduledTask, error) {
	if !e.valid() {
		return scheduledTask{}, ErrInvalid
	}
	var result scheduledTask
	err := s.amend(e.ProjectID, func(state *scheduledState) (bool, error) {
		if e.ID == "" {
			fields := e.scheduledTaskFields
			fields.Title = strings.TrimSpace(fields.Title)
			creationID := e.RequestID
			if creationID == "" {
				var random [16]byte
				if _, err := rand.Read(random[:]); err != nil {
					return false, err
				}
				creationID = hex.EncodeToString(random[:])
			}
			if existing, exists := state.Tasks[creationID]; exists {
				if e.RequestID != "" && existing.Revision == 1 && existing.scheduledTaskFields == fields {
					result = existing
					return false, nil
				}
				return false, ErrBusy
			}
			result = scheduledTask{ID: creationID, Revision: 1, Status: taskDraft, scheduledTaskFields: fields}
		} else {
			current, ok := state.Tasks[e.ID]
			if !ok {
				return false, ErrNotFound
			}
			if current.Revision != e.Revision {
				return false, ErrBusy
			}
			result = current
			if e.Action == "pause" && current.Status == taskPaused || e.Action == "cancel" && current.Status == taskCancelled {
				return false, nil
			}
			if current.Status == taskCancelled || current.Revision == maxScheduledRevision {
				return false, ErrBusy
			}
			switch e.Action {
			case "save":
				result.scheduledTaskFields = e.scheduledTaskFields
				result.Title = strings.TrimSpace(e.Title)
			case "pause":
				result.Status = taskPaused
			case "cancel":
				result.Status = taskCancelled
			}
			result.Revision++
		}
		state.Tasks[result.ID] = result
		return true, nil
	})
	return result, err
}

func (s scheduledState) taskList() []scheduledTask {
	tasks := make([]scheduledTask, 0, len(s.Tasks))
	for _, task := range s.Tasks {
		tasks = append(tasks, task)
	}
	sort.Slice(tasks, func(i, j int) bool {
		if tasks[i].Title != tasks[j].Title {
			return tasks[i].Title < tasks[j].Title
		}
		return tasks[i].ID < tasks[j].ID
	})
	return tasks
}

func (s scheduledState) taskHistory(id string) ([]scheduledOccurrence, error) {
	if _, ok := s.Tasks[id]; !ok {
		return nil, ErrNotFound
	}
	history := make([]scheduledOccurrence, 0, len(s.History[id]))
	for _, record := range s.History[id] {
		history = append(history, record.scheduledOccurrence)
	}
	sort.Slice(history, func(i, j int) bool { return history[i].ScheduledAt.After(history[j].ScheduledAt) })
	return history, nil
}
