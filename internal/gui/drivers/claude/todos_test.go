package claude

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseTodosKeepsOnlyTextAndStatus(t *testing.T) {
	raw := json.RawMessage(`{"todos":[{"content":"Leer el contrato","status":"completed","activeForm":"x"},{"content":"  ","status":"pending"},{"content":"Revisar","status":"in_progress"},{"content":"raro","status":"otro"}]}`)
	got := parseTodos(raw)
	if len(got) != 2 || got[0].Text != "Leer el contrato" || got[0].Status != "completed" || got[1].Status != "in_progress" {
		t.Fatalf("todos = %+v", got)
	}
	long := `{"todos":[{"content":"` + strings.Repeat("a", 500) + `","status":"pending"}]}`
	if got := parseTodos(json.RawMessage(long)); len(got) != 1 || len(got[0].Text) > maxTodoText+4 {
		t.Fatalf("long todo not cut: %d", len(got[0].Text))
	}
	if parseTodos(json.RawMessage(`no`)) != nil {
		t.Fatal("invalid input must yield nothing")
	}
}

func TestTaskListFollowsTaskCreateAndTaskUpdateResults(t *testing.T) {
	p := &protocolState{}
	if !p.applyTaskResult(json.RawMessage(`{"task":{"id":"1","subject":"Leer"}}`)) || !p.applyTaskResult(json.RawMessage(`{"task":{"id":"2","subject":"Escribir"}}`)) {
		t.Fatal("created tasks must change the list")
	}
	if !p.applyTaskResult(json.RawMessage(`{"success":true,"taskId":"1","statusChange":{"from":"pending","to":"completed"}}`)) {
		t.Fatal("a status change must change the list")
	}
	if len(p.tasks) != 2 || p.tasks[0].Status != "completed" || p.tasks[1].Status != "pending" {
		t.Fatalf("tasks = %+v", p.tasks)
	}
	p.applyTaskResult(json.RawMessage(`{"success":true,"taskId":"2","statusChange":{"to":"deleted"}}`))
	if len(p.tasks) != 1 {
		t.Fatalf("deleted task stays: %+v", p.tasks)
	}
	for _, other := range []string{`"texto"`, `[1]`, `{"stdout":"x"}`, `{"success":true,"taskId":"9","statusChange":{"to":"completed"}}`} {
		if p.applyTaskResult(json.RawMessage(other)) {
			t.Fatalf("%s must be ignored", other)
		}
	}
}

func TestBackgroundJobsAreClassifiedAndBounded(t *testing.T) {
	e := wireEvent{}
	if err := json.Unmarshal([]byte(`{"tasks":[{"task_id":"a","task_type":"local_bash","description":"Corre pruebas"},{"task_id":"b","task_type":"local_agent","description":"Revisa"},{"task_id":"","task_type":"x"},{"task_id":"c","task_type":"zzz"}]}`), &e); err != nil {
		t.Fatal(err)
	}
	jobs := parseJobs(e)
	if len(jobs) != 3 || jobs[0].Kind != "command" || jobs[1].Kind != "agent" || jobs[2].Kind != "other" {
		t.Fatalf("jobs = %+v", jobs)
	}
}
