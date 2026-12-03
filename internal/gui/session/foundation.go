package session

import "strings"

const ModeFoundation = "foundation"

// StartWithPrompt uses the official clients' interactive initial prompt flags.
// It is only called after a confirmed, validated foundation phase request.
func (m *Manager) StartWithPrompt(projectID, agent, prompt string, size Size) (Session, error) {
	args, err := foundationPromptArgs(agent, prompt)
	if err != nil {
		return Session{}, err
	}
	return m.start(projectID, agent, ModeFoundation, args, DirectoryCurrent, false, size, nil, "", false)
}

func foundationPromptArgs(agent, prompt string) ([]string, error) {
	if prompt == "" || len(prompt) > maxInput || strings.ContainsAny(prompt, "\r\n\x00") ||
		strings.HasPrefix(prompt, "-") {
		return nil, ErrInvalid
	}
	switch agent {
	case "claude", "codex":
		return []string{prompt}, nil
	case "opencode":
		return []string{"--prompt", prompt}, nil
	default:
		return nil, ErrInvalid
	}
}
