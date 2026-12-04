package codex

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// TestLiveCodex uses disposable files and the official CLI's sign-in. It
// performs no sign-in or work outside the temporary directory.
func TestLiveCodex(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_TEST_CODEX_LIVE") != "1" {
		t.Skip("requires an explicitly enabled Codex subscription integration test")
	}
	if runtime.GOOS != "windows" {
		t.Skip("mediated patch currently requires Windows directory pinning")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
	defer cancel()
	folder := t.TempDir()
	sess, err := New("codex").Start(ctx, drivers.SessionSpec{Directory: folder})
	if err != nil {
		t.Fatalf("start compatible app server: %v", err)
	}
	defer sess.Close()
	for _, test := range []struct {
		path     string
		before   string
		marker   string
		decision drivers.Decision
	}{
		{"gui22-approve.txt", "", "MARCADOR_GUI22_APROBADO", drivers.Allow},
		{"gui22-reject.txt", "", "MARCADOR_GUI22_RECHAZADO", drivers.Deny},
		{"gui22-edit.txt", "MARCADOR_ORIGINAL\n", "MARCADOR_EDITADO", drivers.Allow},
	} {
		op := drivers.CreateFile
		prompt := "Llamá a active_stack_patch (operation add) una sola vez para crear solamente " + test.path +
			" en la carpeta actual, con una línea exacta que diga " + test.marker + " y un salto final" +
			"."
		if test.before != "" {
			op = drivers.EditFile
			if err := os.WriteFile(filepath.Join(folder, test.path), []byte(test.before), 0600); err != nil {
				t.Fatal(err)
			}
			prompt = "Llamá a active_stack_patch (operation update) una sola vez, con path " + test.path +
				" y diff exacto: @@ -1 +1 @@\n-" + test.before + "+" + test.marker + "\n"
		}
		prompt = "Prueba local descartable. " + prompt + " No uses shell ni otras herramientas. " +
			"Si se deniega el permiso, no reintentes. Respondé en una frase en español qué ocurrió."
		if err := sess.Send(ctx, drivers.Message{Text: prompt}); err != nil {
			t.Fatal(err)
		}
		prompted, answered := false, false
	events:
		for {
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case event, ok := <-sess.Events():
				if !ok {
					t.Fatal("session ended prematurely")
				}
				switch event.Type {
				case "approval.requested":
					a := event.Approval
					decision := drivers.Deny
					if !prompted && a.Operation == op && a.Path == test.path &&
						a.Before == test.before && a.After == test.marker+"\n" {
						decision = test.decision
						prompted = true
					}
					if err := sess.Decide(ctx, a.ID, decision); err != nil {
						t.Fatal(err)
					}
				case "assistant.completed":
					answered = answered || strings.TrimSpace(event.Text) != ""
				case "turn.completed":
					break events
				case "turn.failed":
					t.Fatal("Codex turn failed")
				}
			}
		}
		actual, err := os.ReadFile(filepath.Join(folder, test.path))
		if !prompted || !answered || (test.decision == drivers.Allow && (err != nil || string(actual) != test.marker+"\n")) ||
			(test.decision == drivers.Deny && !os.IsNotExist(err)) {
			t.Fatalf("unexpected %s outcome (prompted=%v, answered=%v, file present=%v)", test.decision, prompted, answered, err == nil)
		}
		t.Logf("%s %s: exact permission prompt, assistant response present, marker present=%v", op, test.decision, err == nil)
	}
}
