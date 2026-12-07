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
