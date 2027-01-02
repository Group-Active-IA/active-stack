package tui

import (
	"errors"
	"fmt"
	"io"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
)

var enter = tea.KeyMsg{Type: tea.KeyEnter}

func press(t *testing.T, m Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func TestStartersShowTheResult(t *testing.T) {
	for name, tt := range map[string]struct {
		code int
		want []string
		not  string
	}{
		"failed":    {1, []string{"Starter X", "failed", "no space left"}, "installed"},
		"installed": {0, []string{"Starter X", "installed"}, "failed"},
	} {
		t.Run(name, func(t *testing.T) {
			runs := 0
			m := newModel(ModelDeps{
				Starters: []model.Starter{{ID: "x", Name: "Starter X"}},
				RunStarter: func(_, _ string, _ []model.Agent, w io.Writer) int {
					runs++
					if tt.code != 0 {
						fmt.Fprintln(w, "Installation failed: no space left")
					}
					return tt.code
				},
			})
			m.Screen = ScreenStarters
			m, cmd := press(t, m, enter)
			if cmd == nil || !contains(m.View(), "Installing") {
				t.Fatalf("nothing says that it is running:\n%s", m.View())
			}
			m, second := press(t, m, enter)
			if second != nil {
				t.Fatal("the second Enter started it again")
			}
			if m, _ = press(t, m, tea.KeyMsg{Type: tea.KeyEsc}); m.Screen != ScreenStarters {
				t.Fatal("Esc left the screen while it was running")
			}
			m, _ = press(t, m, cmd())
			for _, want := range tt.want {
				if !contains(m.View(), want) {
					t.Errorf("missing %q:\n%s", want, m.View())
				}
			}
			if contains(m.View(), tt.not) {
				t.Errorf("unexpected %q:\n%s", tt.not, m.View())
			}
			if _, again := press(t, m, enter); runs != 1 || again == nil {
				t.Errorf("runs = %d, can run again = %v", runs, again != nil)
			}
		})
	}
}

func TestHub_UpdateIgnoresEnterWhileRunning(t *testing.T) {
	m := newModel(ModelDeps{RunUpdate: func() (string, error) { return "done", nil }})
	m.Cursor = hubUpdate
	m, cmd := press(t, m, enter)
	m, second := press(t, m, enter)
	if second != nil || !contains(m.View(), "Updating") {
		t.Fatalf("second Enter: started=%v\n%s", second != nil, m.View())
	}
	m, _ = press(t, m, tea.KeyMsg{Type: tea.KeyUp})
	if !contains(m.View(), "Updating") {
		t.Error("moving the cursor hid the update")
	}
	m.Cursor = hubInstall
	if m, _ = press(t, m, enter); m.Screen != ScreenWelcome {
		t.Error("an install started during the update")
	}
	m, _ = press(t, m, cmd())
	m.Cursor = hubUpdate
	if _, again := press(t, m, enter); again == nil {
		t.Error("the update cannot run again")
	}
}

// The pipeline reports a degraded step as succeeded right afterwards.
func TestDegradedStepStaysVisible(t *testing.T) {
	m := newModel(ModelDeps{})
	m.stepRows = []stepRow{{stepID: "verify-hook"}}
	m.applyProgressEvent(pipeline.ProgressEvent{StepID: "verify-hook", Status: pipeline.StepStatusDegraded, Err: errors.New("engram is not in PATH")})
	m.applyProgressEvent(pipeline.ProgressEvent{StepID: "verify-hook", Status: pipeline.StepStatusSucceeded})
	if view := m.viewComplete(); !contains(view, "engram is not in PATH") {
		t.Errorf("the warning is not shown:\n%s", view)
	}
}
