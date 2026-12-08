package claude

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// TestLiveTasksBashAndSubagents runs the real CLI. It is opt-in
// (ACTIVE_STACK_LIVE=1) because it needs the Claude Code binary and a signed-in account.
func TestLiveTasksBashAndSubagents(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_LIVE") != "1" {
		t.Skip("set ACTIVE_STACK_LIVE=1 to run against the real Claude Code")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	session, err := NewPermissionVerification("claude").Start(ctx, drivers.SessionSpec{Directory: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	prompt := `Hacé estas tres cosas en orden: 1) con TaskCreate creá la tarea "Probar". 2) Marcala completed con TaskUpdate. 3) Ejecutá con Bash el comando: touch prueba.txt. Después respondé listo.`
	if err := session.Send(ctx, drivers.Message{Text: prompt}); err != nil {
		t.Fatal(err)
	}
	var todos, shown, done bool
	for ev := range session.Events() {
		t.Logf("evento %s %q", ev.Type, ev.Text)
		switch ev.Type {
		case "todo.updated":
			t.Logf("todos %+v", ev.Todos)
			todos = true
		case "approval.requested":
			t.Logf("aprobación %s %s", ev.Approval.Tool, ev.Approval.Input)
			shown = shown || ev.Approval.Tool == "Bash"
			if err := session.Decide(ctx, ev.Approval.ID, drivers.Allow); err != nil {
				t.Fatal(err)
			}
		case "turn.completed", "turn.failed":
			done = true
		}
		if done {
			break
		}
	}
	if !todos || !shown {
		t.Fatalf("todos=%v bashAprobacion=%v", todos, shown)
	}
}
