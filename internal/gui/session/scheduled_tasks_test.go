package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const scheduledProjectOne = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const scheduledProjectTwo = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
const scheduledOwner = "cccccccccccccccccccccccccccccccc"
const scheduledCreation = "dddddddddddddddddddddddddddddddd"

func scheduledTestEdit() scheduledTaskEdit {
	return scheduledTaskEdit{ProjectID: scheduledProjectOne, Action: "save", scheduledTaskFields: scheduledTaskFields{
		Title: " Check the release ", Prompt: "Retain the prompt verbatim.\n",
		Frequency: "daily", Date: "2026-12-11", Time: "10:00", Zone: "America/Argentina/Mendoza",
	}}
}

func TestScheduledTasksHTTPUsesRegisteredProjectAndKeepsLocalDrafts(t *testing.T) {
	home, projectOne, projectTwo := t.TempDir(), t.TempDir(), t.TempDir()
	manager := NewManager(chatStartProjects{scheduledProjectOne: projectOne, scheduledProjectTwo: projectTwo}, nil)
	manager.ConfigureScheduledTasks(home)
	if manager.scheduledTasks.authority != nil {
		t.Fatal("the panel must not configure an unattended execution authority")
	}
	t.Cleanup(manager.Close)
	path := "/api/v1/chat/scheduled-tasks"
	request := func(method, suffix string, input any, status int) *httptest.ResponseRecorder {
		t.Helper()
		raw, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(method, path+suffix, strings.NewReader(string(raw)))
		w := httptest.NewRecorder()
		manager.ServeChat(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: %d, want %d: %s", method, suffix, w.Code, status, w.Body)
		}
		return w
	}
	q := "?projectId=" + scheduledProjectOne
	empty := request(http.MethodGet, q, nil, http.StatusOK)
	if empty.Body.String() != "{\"tasks\":[],\"unattendedEnabled\":false}\n" {
		t.Fatalf("empty scheduled tasks: %s", empty.Body)
	}
	if _, err := os.Stat(filepath.Join(home, ".active-stack")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("empty read created profile storage: %v", err)
	}
	edit := scheduledTestEdit()
	edit.RequestID = scheduledCreation
	var task scheduledTask
	created := request(http.MethodPost, "", edit, http.StatusOK)
	if err := json.Unmarshal(created.Body.Bytes(), &task); err != nil {
		t.Fatal(err)
	}
	if task.ID != scheduledCreation || task.Title != "Check the release" || task.Prompt != edit.Prompt ||
		task.Status != taskDraft || task.Revision != 1 {
		t.Fatalf("invalid draft: %+v", task)
	}
	if retry := request(http.MethodPost, "", edit, http.StatusOK); retry.Body.String() != created.Body.String() {
		t.Fatalf("creation replay changed the draft: %s", retry.Body)
	}
	changedReplay := edit
	changedReplay.Title = "A different draft"
	request(http.MethodPost, "", changedReplay, http.StatusConflict)
	history := request(http.MethodGet, q+"&taskId="+task.ID, nil, http.StatusOK)
	if history.Body.String() != "{\"history\":[]}\n" {
		t.Fatalf("empty history: %s", history.Body)
	}
	request(http.MethodGet, "?projectId="+scheduledProjectTwo+"&taskId="+task.ID, nil, http.StatusNotFound)
	request(http.MethodGet, "?projectId=unregistered", nil, http.StatusNotFound)
	request(http.MethodPost, "", map[string]any{"projectId": scheduledProjectOne, "action": "reserve"}, http.StatusBadRequest)
	request(http.MethodPost, "", map[string]any{"projectId": scheduledProjectOne, "action": "enable"}, http.StatusBadRequest)
	request(http.MethodPost, "", map[string]any{"projectId": scheduledProjectOne, "action": "run", "id": task.ID, "revision": task.Revision}, http.StatusBadRequest)
	request(http.MethodPost, "", map[string]any{"projectId": scheduledProjectOne, "action": "pause", "status": "running"}, http.StatusBadRequest)
	request(http.MethodPut, "", nil, http.StatusMethodNotAllowed)
	request(http.MethodPost, "", scheduledTaskEdit{ProjectID: scheduledProjectTwo, Action: "pause", ID: task.ID, Revision: 1}, http.StatusNotFound)

	pause := scheduledTaskEdit{ProjectID: scheduledProjectOne, Action: "pause", ID: task.ID, Revision: 1}
	paused := request(http.MethodPost, "", pause, http.StatusOK)
	if err := json.Unmarshal(paused.Body.Bytes(), &task); err != nil || task.Revision != 2 || task.Status != taskPaused {
		t.Fatalf("pause: %s, %v", paused.Body, err)
	}
	conflict := request(http.MethodPost, "", pause, http.StatusConflict)
	if conflict.Body.String() != "{\"code\":\"conflict\"}\n" {
		t.Fatalf("conflict response: %s", conflict.Body)
	}
	pause.Revision = 2
	request(http.MethodPost, "", pause, http.StatusOK)

	edit.RequestID, edit.ID, edit.Revision, edit.Date = "", task.ID, 2, "2026-12-20"
	updated := request(http.MethodPost, "", edit, http.StatusOK)
	if err := json.Unmarshal(updated.Body.Bytes(), &task); err != nil || task.Revision != 3 || task.Status != taskPaused || task.Date != edit.Date {
		t.Fatalf("update paused: %s, %v", updated.Body, err)
	}
	cancel := scheduledTaskEdit{ProjectID: scheduledProjectOne, Action: "cancel", ID: task.ID, Revision: 3}
	cancelled := request(http.MethodPost, "", cancel, http.StatusOK)
	if err := json.Unmarshal(cancelled.Body.Bytes(), &task); err != nil || task.Revision != 4 || task.Status != taskCancelled {
		t.Fatalf("cancel: %s, %v", cancelled.Body, err)
	}
	edit.Revision = 4
	request(http.MethodPost, "", edit, http.StatusConflict)

	// A new manager serves the same profile without launching an agent or
	// activating the task. Retain cancelled tasks and their history.
	reopened := NewManager(chatStartProjects{scheduledProjectOne: projectOne, scheduledProjectTwo: projectTwo}, nil)
	reopened.ConfigureScheduledTasks(home)
	t.Cleanup(reopened.Close)
	manager = reopened
	list := request(http.MethodGet, q, nil, http.StatusOK)
	var loaded struct {
		Tasks             []scheduledTask `json:"tasks"`
		UnattendedEnabled bool            `json:"unattendedEnabled"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &loaded); err != nil || len(loaded.Tasks) != 1 ||
		loaded.Tasks[0] != task || loaded.UnattendedEnabled {
		t.Fatalf("stored list: %s, %v", list.Body, err)
	}
	request(http.MethodGet, q+"&taskId="+task.ID, nil, http.StatusOK)
	for _, project := range []string{projectOne, projectTwo} {
		if entries, err := os.ReadDir(project); err != nil || len(entries) != 0 {
			t.Fatalf("project contents changed: %v, %v", entries, err)
		}
	}
}

func TestScheduledTaskValidationAndUnrecognizedSchema(t *testing.T) {
	home := t.TempDir()
	store := newScheduledTaskStore(home)
	for _, change := range []func(*scheduledTaskEdit){
		func(e *scheduledTaskEdit) { e.Title = "\n" },
		func(e *scheduledTaskEdit) { e.Title = strings.Repeat("é", 101) },
		func(e *scheduledTaskEdit) { e.Prompt = strings.Repeat("p", maxScheduledPrompt+1) },
		func(e *scheduledTaskEdit) { e.Frequency = "hourly" },
		func(e *scheduledTaskEdit) { e.Zone = "Local" },
		func(e *scheduledTaskEdit) { e.Date = "2026-02-29" },
		func(e *scheduledTaskEdit) { e.Time = "8:03" },
		func(e *scheduledTaskEdit) { e.RequestID = "untrusted-path" },
	} {
		edit := scheduledTestEdit()
		change(&edit)
		if _, err := store.edit(edit); !errors.Is(err, ErrInvalid) {
			t.Fatalf("accepted invalid edit: %v", err)
		}
	}
	root, err := guiProjectProfileRoot(home, "scheduled-tasks", scheduledProjectOne, true)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	invalid := []byte(`{"schemaVersion":2,"tasks":{},"history":{}}`)
	if err := root.WriteFile(scheduledStateFile, invalid, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.edit(scheduledTestEdit()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("overwrote incompatible storage: %v", err)
	}
	raw, err := root.ReadFile(scheduledStateFile)
	if err != nil || string(raw) != string(invalid) {
		t.Fatalf("unexpected state after rejected update: %s, %v", raw, err)
	}
}

type scheduledTestAuthority struct {
	stopped          bool
	blocked          bool
	dispatchableFrom time.Time
}

func (a scheduledTestAuthority) attestReservation(_ string, _ scheduledTask, _ time.Time) (scheduledAttestation, error) {
	if a.blocked || a.stopped {
		return scheduledAttestation{}, ErrUnavailable
	}
	dispatchableFrom := a.dispatchableFrom
	if dispatchableFrom.IsZero() {
		dispatchableFrom = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	return scheduledAttestation{owner: scheduledOwner, dispatchableFrom: dispatchableFrom}, nil
}

func (a scheduledTestAuthority) confirmOwnerStopped(_, owner string) error {
	if a.stopped && owner == scheduledOwner {
		return nil
	}
	return ErrBusy
}

func scheduledTime(day, hour, minute int) time.Time {
	return time.Date(2026, time.December, day, hour, minute, 0, 0, time.UTC)
}

func TestScheduledReservationSerializesAcrossStoresAndPreservesEveryKey(t *testing.T) {
	home := t.TempDir()
	store := newScheduledTaskStore(home)
	store.now = func() time.Time { return scheduledTime(14, 15, 0) }
	task, err := store.edit(scheduledTestEdit())
	if err != nil {
		t.Fatal(err)
	}
	at := scheduledTime(11, 13, 0)
	if _, err := store.reserve(scheduledProjectOne, task.ID, task.Revision, at); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("production store reserved without an authority: %v", err)
	}
	store.authority = scheduledTestAuthority{}
	second := &scheduledTaskStore{home: home, now: store.now, authority: store.authority}
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, worker := range []*scheduledTaskStore{store, second} {
		wg.Go(func() {
			record, err := worker.reserve(scheduledProjectOne, task.ID, task.Revision, at)
			if err == nil && (record.Status != occurrenceReserved || record.Owner != scheduledOwner) {
				err = fmt.Errorf("invalid record %+v", record)
			}
			results <- err
		})
	}
	wg.Wait()
	close(results)
	counts := map[error]int{}
	for result := range results {
		counts[result]++
	}
	if counts[nil] != 1 || counts[ErrBusy] != 1 {
		t.Fatalf("reservation outcomes: %v", counts)
	}
	next := scheduledTime(12, 13, 0)
	overlap, err := second.reserve(scheduledProjectOne, task.ID, task.Revision, next)
	if err != nil || overlap.Status != occurrenceSkipped {
		t.Fatalf("overlapping occurrence: %+v, %v", overlap, err)
	}
	if err := second.changeOccurrence(scheduledProjectOne, task.ID, at, scheduledOwner, occurrenceRunning); err != nil {
		t.Fatal(err)
	}
	// An ambiguous reply to the running transition cannot permit a second start.
	if err := store.changeOccurrence(scheduledProjectOne, task.ID, at, scheduledOwner, occurrenceRunning); !errors.Is(err, ErrBusy) {
		t.Fatalf("running transition replay could start again: %v", err)
	}
	if err := store.changeOccurrence(scheduledProjectOne, task.ID, at, scheduledOwner, occurrenceFinished); err != nil {
		t.Fatal(err)
	}
	for _, repeated := range []time.Time{at, next} {
		if _, err := second.reserve(scheduledProjectOne, task.ID, task.Revision, repeated); !errors.Is(err, ErrBusy) {
			t.Fatalf("terminal key accepted again: %v", err)
		}
	}
	later := scheduledTime(13, 13, 0)
	if record, err := second.reserve(scheduledProjectOne, task.ID, task.Revision, later); err != nil || record.Status != occurrenceReserved {
		t.Fatalf("reservation after terminal result: %+v, %v", record, err)
	}
	state, err := newScheduledTaskStore(home).read(scheduledProjectOne)
	if err != nil {
		t.Fatal(err)
	}
	history, err := state.taskHistory(task.ID)
	if err != nil || len(history) != 3 || history[0].Status != occurrenceReserved ||
		history[1].Status != occurrenceSkipped || history[2].Status != occurrenceFinished {
		t.Fatalf("reopened history: %+v, %v", history, err)
	}
	b, err := json.Marshal(history)
	if err != nil || strings.Contains(string(b), "owner") || strings.Contains(string(b), "taskRevision") {
		t.Fatalf("internal details in public history: %s, %v", b, err)
	}
}

func TestScheduledRecoveryRequiresFormerOwnerProofAndKeepsHistory(t *testing.T) {
	home := t.TempDir()
	store := &scheduledTaskStore{home: home, now: func() time.Time { return scheduledTime(15, 13, 0) }, authority: scheduledTestAuthority{}}
	first, err := store.edit(scheduledTestEdit())
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.edit(scheduledTestEdit())
	if err != nil {
		t.Fatal(err)
	}
	firstAt, secondAt := scheduledTime(11, 13, 0), scheduledTime(12, 13, 0)
	if _, err := store.reserve(scheduledProjectOne, first.ID, first.Revision, firstAt); err != nil {
		t.Fatal(err)
	}
	if _, err := store.reserve(scheduledProjectOne, second.ID, second.Revision, secondAt); err != nil {
		t.Fatal(err)
	}
	if err := store.changeOccurrence(scheduledProjectOne, second.ID, secondAt, scheduledOwner, occurrenceRunning); err != nil {
		t.Fatal(err)
	}
	if err := store.recoverUnfinished(scheduledProjectOne, scheduledOwner); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("live owner recovery succeeded: %v", err)
	}
	reopened := &scheduledTaskStore{home: home, now: func() time.Time { return scheduledTime(16, 13, 0) }, authority: scheduledTestAuthority{stopped: true}}
	if err := reopened.recoverUnfinished(scheduledProjectOne, scheduledOwner); err != nil {
		t.Fatal(err)
	}
	if err := reopened.recoverUnfinished(scheduledProjectOne, scheduledOwner); err != nil {
		t.Fatal(err)
	}
	state, err := reopened.read(scheduledProjectOne)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{first.ID, second.ID} {
		task, history := state.Tasks[id], state.History[id]
		if task.Status != taskPaused || task.Revision != 2 || len(history) != 1 ||
			history[0].Status != occurrenceUncertain || history[0].TaskRevision != 1 || !history[0].UpdatedAt.Equal(reopened.now()) {
			t.Fatalf("recovery failed: %+v, %+v", task, history)
		}
		if _, err := store.reserve(scheduledProjectOne, id, task.Revision, scheduledTime(15, 13, 0)); !errors.Is(err, ErrBusy) {
			t.Fatalf("suspended task was reserved: %v", err)
		}
	}
}

func TestScheduledExpiredSlotDoesNotStartRetroactively(t *testing.T) {
	now := scheduledTime(14, 13, 0)
	startedAt := scheduledTime(13, 13, 0)
	store := &scheduledTaskStore{home: t.TempDir(), now: func() time.Time { return now }, authority: scheduledTestAuthority{dispatchableFrom: startedAt}}
	task, err := store.edit(scheduledTestEdit())
	if err != nil {
		t.Fatal(err)
	}
	missed := scheduledTime(12, 13, 0)
	if record, err := store.reserve(scheduledProjectOne, task.ID, task.Revision, missed); err != nil || record.Status != occurrenceExpired {
		t.Fatalf("missed occurrence: %+v, %v", record, err)
	}
	if err := store.changeOccurrence(scheduledProjectOne, task.ID, missed, scheduledOwner, occurrenceRunning); !errors.Is(err, ErrBusy) {
		t.Fatalf("expired occurrence could start: %v", err)
	}
	if record, err := store.reserve(scheduledProjectOne, task.ID, task.Revision, startedAt); err != nil || record.Status != occurrenceReserved {
		t.Fatalf("startup boundary: %+v, %v", record, err)
	}
	if _, err := store.reserve(scheduledProjectOne, task.ID, task.Revision, scheduledTime(15, 13, 0)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("future occurrence reserved: %v", err)
	}
	store.authority = scheduledTestAuthority{dispatchableFrom: startedAt.Add(time.Second)}
	if err := store.changeOccurrence(scheduledProjectOne, task.ID, startedAt, scheduledOwner, occurrenceRunning); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("changed service window permitted start: %v", err)
	}
}

func TestScheduledReservationValidatesRevisionAndCanonicalCivilTime(t *testing.T) {
	store := &scheduledTaskStore{home: t.TempDir(), now: func() time.Time {
		return time.Date(2026, time.November, 3, 0, 0, 0, 0, time.UTC)
	}, authority: scheduledTestAuthority{}}
	edit := scheduledTestEdit()
	edit.Date, edit.Time, edit.Zone, edit.Frequency = "2026-11-01", "01:30", "America/New_York", "weekly"
	task, err := store.edit(edit)
	if err != nil {
		t.Fatal(err)
	}
	first := time.Date(2026, time.November, 1, 5, 30, 0, 0, time.UTC)
	for _, invalid := range []time.Time{
		first.Add(time.Hour),
		first.Add(time.Nanosecond),
		first.Add(24 * time.Hour),
		first.In(time.FixedZone("fake UTC", 0)),
	} {
		if _, err := store.reserve(scheduledProjectOne, task.ID, task.Revision, invalid); !errors.Is(err, ErrInvalid) {
			t.Fatalf("accepted a noncanonical UTC occurrence %v: %v", invalid, err)
		}
	}
	if _, err := store.reserve(scheduledProjectOne, task.ID, task.Revision+1, first); !errors.Is(err, ErrBusy) {
		t.Fatalf("stale revision reserved: %v", err)
	}
	if _, err := store.reserve(scheduledProjectOne, task.ID, task.Revision, first); err != nil {
		t.Fatal(err)
	}
	edit.ID, edit.Revision, edit.Title = task.ID, task.Revision, "Title edited after reservation"
	task, err = store.edit(edit)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.changeOccurrence(scheduledProjectOne, task.ID, first, scheduledOwner, occurrenceRunning); !errors.Is(err, ErrBusy) {
		t.Fatalf("edited reservation started with stale attestation: %v", err)
	}
	if err := store.changeOccurrence(scheduledProjectOne, task.ID, first, scheduledOwner, occurrenceSkipped); err != nil {
		t.Fatal(err)
	}
}

func TestScheduledReservationAcrossProcesses(t *testing.T) {
	const helperHome = "ACTIVE_STACK_TEST_SCHEDULED_RESERVE_HOME"
	if home := os.Getenv(helperHome); home != "" {
		store := &scheduledTaskStore{home: home, now: func() time.Time { return scheduledTime(11, 13, 0) }, authority: scheduledTestAuthority{}}
		record, err := store.reserve(scheduledProjectOne, scheduledCreation, 1, scheduledTime(11, 13, 0))
		if errors.Is(err, ErrBusy) {
			fmt.Println("scheduled-fixture busy")
			return
		}
		if err != nil || record.Status != occurrenceReserved {
			t.Fatalf("reserve: %+v, %v", record, err)
		}
		fmt.Println("scheduled-fixture reserved")
		return
	}
	home := t.TempDir()
	store := newScheduledTaskStore(home)
	edit := scheduledTestEdit()
	edit.RequestID = scheduledCreation
	if _, err := store.edit(edit); err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan string, 2)
	for range 2 {
		go func() {
			cmd := exec.CommandContext(t.Context(), executable, "-test.run=^TestScheduledReservationAcrossProcesses$", "-test.v")
			cmd.Env = append(os.Environ(), helperHome+"="+home)
			output, err := cmd.CombinedOutput()
			results <- fmt.Sprintf("%v %s", err, output)
		}()
	}
	both := <-results + <-results
	if strings.Count(both, "scheduled-fixture reserved") != 1 || strings.Count(both, "scheduled-fixture busy") != 1 ||
		strings.Count(both, "<nil>") != 2 {
		t.Fatalf("expected one reservation and one conflict in different processes: %s", both)
	}
	state, err := store.read(scheduledProjectOne)
	if err != nil || len(state.History[scheduledCreation]) != 1 {
		t.Fatalf("stored reservation missing or duplicated: %+v, %v", state.History[scheduledCreation], err)
	}
}

func TestScheduledPauseRetainsRunningOutcome(t *testing.T) {
	store := &scheduledTaskStore{home: t.TempDir(), now: func() time.Time { return scheduledTime(11, 13, 0) }, authority: scheduledTestAuthority{}}
	task, err := store.edit(scheduledTestEdit())
	if err != nil {
		t.Fatal(err)
	}
	at := scheduledTime(11, 13, 0)
	if _, err := store.reserve(scheduledProjectOne, task.ID, task.Revision, at); err != nil {
		t.Fatal(err)
	}
	store.authority = scheduledTestAuthority{blocked: true}
	if err := store.changeOccurrence(scheduledProjectOne, task.ID, at, scheduledOwner, occurrenceRunning); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("changed effective policy allowed running: %v", err)
	}
	store.authority = scheduledTestAuthority{}
	if err := store.changeOccurrence(scheduledProjectOne, task.ID, at, scheduledOwner, occurrenceRunning); err != nil {
		t.Fatal(err)
	}
	pause := scheduledTaskEdit{ProjectID: scheduledProjectOne, Action: "pause", ID: task.ID, Revision: task.Revision}
	if _, err := store.edit(pause); err != nil {
		t.Fatal(err)
	}
	if err := store.changeOccurrence(scheduledProjectOne, task.ID, at, scheduledOwner, occurrenceFinished); err != nil {
		t.Fatal(err)
	}
	state, err := store.read(scheduledProjectOne)
	if err != nil {
		t.Fatal(err)
	}
	history := state.History[task.ID]
	if len(history) != 1 || history[0].Status != occurrenceFinished || history[0].TaskRevision != task.Revision ||
		state.Tasks[task.ID].Status != taskPaused || state.Tasks[task.ID].Revision != 2 {
		t.Fatalf("pause lost the old revision's outcome: %+v, %+v", state.Tasks[task.ID], history)
	}
}
