package tui

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// starterRunMsg carries the result of a RunStarter invocation.
type starterRunMsg struct {
	name     string
	exitCode int
	output   string
}

// starterResult is what the screen says about a finished run. A failure shows
// the end of the output, where the reason is.
func starterResult(msg starterRunMsg) string {
	if msg.exitCode == 0 {
		return msg.name + " installed."
	}
	const last = 6
	lines := strings.Split(strings.TrimSpace(msg.output), "\n")
	if len(lines) > last {
		lines = lines[len(lines)-last:]
	}
	return strings.TrimSpace(msg.name + " failed.\n" + strings.Join(lines, "\n"))
}

// enterStarters transitions the model to ScreenStarters.
func (m Model) enterStarters() (tea.Model, tea.Cmd) {
	m.Screen = ScreenStarters
	m.Cursor = 0
	m.starterNotice = ""
	return m, nil
}

// viewStarters renders the starters list screen.
func (m Model) viewStarters() string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render("Starters") + "\n\n")
	if len(m.deps.Starters) == 0 {
		sb.WriteString(dimStyle.Render("No starters available.") + "\n")
		sb.WriteString("\nEsc = back\n")
		return sb.String()
	}
	for i, s := range m.deps.Starters {
		cursor := "  "
		if m.Cursor == i {
			cursor = "> "
		}
		// TODO(i18n): localize TUI — pinned to "es" so TUI output stays
		// byte-identical (L2, catalog-localized-descriptions).
		desc := s.Description.Localized("es")
		if desc != "" {
			sb.WriteString(fmt.Sprintf("%s%s — %s\n", cursor, s.Name, desc))
		} else {
			sb.WriteString(fmt.Sprintf("%s%s\n", cursor, s.Name))
		}
	}
	if m.starterNotice != "" {
		style := dimStyle
		if m.starterFailed {
			style = errorStyle
		}
		sb.WriteString("\n" + style.Render(m.starterNotice) + "\n")
	}
	if m.starterRunning {
		return sb.String()
	}
	sb.WriteString("\nEnter = install into current dir  Esc = back\n")
	return sb.String()
}

// handleStartersKey handles keyboard input on ScreenStarters.
func (m Model) handleStartersKey(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Type == tea.KeyCtrlC {
		return m, tea.Quit
	}
	if m.starterRunning {
		return m, nil
	}
	switch key.Type {
	case tea.KeyUp:
		if m.Cursor > 0 {
			m.Cursor--
		}
	case tea.KeyDown:
		if m.Cursor < len(m.deps.Starters)-1 {
			m.Cursor++
		}
	case tea.KeyEnter:
		if len(m.deps.Starters) == 0 {
			break
		}
		if m.Cursor >= len(m.deps.Starters) {
			break
		}
		if m.deps.RunStarter == nil {
			break
		}
		starter := m.deps.Starters[m.Cursor]
		cwd, err := os.Getwd()
		if err != nil {
			cwd = "."
		}
		runFn := m.deps.RunStarter
		agents := m.deps.AvailableAgents
		m.starterRunning, m.starterFailed = true, false
		m.starterNotice = "Installing " + starter.Name + "..."
		return m, func() tea.Msg {
			var output bytes.Buffer
			code := runFn(starter.ID, cwd, agents, &output)
			return starterRunMsg{name: starter.Name, exitCode: code, output: output.String()}
		}
	case tea.KeyEsc:
		m.Screen = m.prevScreen
		m.Cursor = 0
	}
	return m, nil
}
