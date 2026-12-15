package session

import (
	"crypto/rand"
	"fmt"
	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

type startOption func(*startOptions)

type startOptions struct {
	resume *resumeSpec
	effort string
	// OpenCode only: the agent to open with and the saved conversation to continue.
	profile      string
	conversation string
}

type resumeSpec struct {
	record    Session
	directory string
}

var agentSessionPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

func (m *Manager) record(projectID, id string) (Session, bool) {
	if s := m.get(id); s != nil && s.info.ProjectID == projectID {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.info, true
	}
	if m.store != nil {
		for _, info := range m.store.List(projectID) {
			if info.ID == id {
				return info, true
			}
		}
	}
	return Session{}, false
}

// resumableID says whether the saved id lets the panel reopen that agent's
// conversation.
func resumableID(agent, id string) bool {
	switch agent {
	case claudeAgentID:
		return agentSessionPattern.MatchString(id)
	case openCodeAgentID:
		return openCodeSessionPattern.MatchString(id)
	}
	return false
}

// resumeDirectory returns the folder a stopped session may be relaunched in: the
// project folder, or the worktree this application created for that very
// session. Anything else is refused, whatever the saved record says.
func (m *Manager) resumeDirectory(projectID string, record Session) (string, error) {
	root, err := m.resolver.OpenProject(projectID)
	if err != nil {
		return "", ErrUnavailable
	}
	defer root.Close()
	if !record.Isolated {
		if !sameDirectory(record.Directory, root.Name()) {
			return "", ErrUnavailable
		}
		return root.Name(), nil
	}
	base, err := m.workspacePolicy.storage()
	if err != nil {
		return "", ErrUnavailable
	}
	// The worktree belongs to the first session that created it, not to the
	// id of each relaunch.
	key := record.WorktreeID
	if key == "" {
		key = record.ID
	}
	if !historyID(key) {
		return "", ErrUnavailable
	}
	owned := filepath.Join(base, key)
	if filepath.Clean(record.Directory) != filepath.Clean(owned) {
		return "", ErrUnavailable
	}
	if info, err := os.Stat(owned); err != nil || !info.IsDir() {
		return "", ErrUnavailable
	}
	return owned, nil
}

// Resume relaunches a stopped Claude or OpenCode terminal with the same
// conversation (claude --resume, opencode --session), in the same folder. The old tab is replaced and keeps its
// number. It does not keep any process alive across GUI restarts.
//
// With a model or effort it changes them on the way: the conversation is the
// same, the process is new. A tab still running is stopped first for that.
func (m *Manager) Resume(projectID, id string, size Size, change drivers.ModelSelection) (Session, error) {
	if !historyID(projectID) || !historyID(id) || !change.Valid() {
		return Session{}, ErrInvalid
	}
	if live := m.get(id); live != nil && change != (drivers.ModelSelection{}) {
		current, found := m.record(projectID, id)
		if !found {
			return Session{}, ErrNotFound
		}
		// Check everything before stopping: a refusal must not cost the open tab. A
		// conversation Claude has not saved yet (nothing written) cannot be resumed.
		if !resumableID(current.Agent, current.AgentSessionID) ||
			!validSessionModel(current.Agent, change.Model) || !validSessionEffort(current.Agent, change.Effort) {
			return Session{}, ErrInvalid
		}
		if current.Agent == claudeAgentID && !m.hasConversation(current.AgentSessionID) {
			return Session{}, ErrBusy
		}
		if err := m.Stop(id); err != nil {
			return Session{}, err
		}
	}
	record, found := m.record(projectID, id)
	if !found {
		return Session{}, ErrNotFound
	}
	if live := m.get(id); live != nil {
		select {
		case <-live.done:
		default:
			return Session{}, ErrBusy
		}
	}
	if !resumableID(record.Agent, record.AgentSessionID) {
		return Session{}, ErrInvalid
	}
	directory, err := m.resumeDirectory(projectID, record)
	if err != nil {
		return Session{}, err
	}
	if change.Model != "" {
		record.Model = change.Model
	}
	if change.Effort != "" {
		record.Effort = change.Effort
	}
	if !validSessionModel(record.Agent, record.Model) || !validSessionEffort(record.Agent, record.Effort) {
		return Session{}, ErrInvalid
	}
	args := []string{"--resume", record.AgentSessionID}
	if record.Agent == openCodeAgentID {
		args[0] = "--session"
	}
	if record.Model != "" {
		args = slices.Concat(args, []string{"--model", record.Model})
	}
	if record.Effort != "" {
		args = slices.Concat(args, []string{"--effort", record.Effort})
	}
	if record.Profile != "" {
		args = slices.Concat(args, []string{"--agent", record.Profile})
	}
	item := record.WorkItem
	var workItem *WorkItem
	if item.ID != "" {
		workItem = &item
	}
	started, err := m.start(projectID, record.Agent, record.Mode, args, DirectoryCurrent, false, size, workItem, record.Model, false,
		func(o *startOptions) {
			o.resume = &resumeSpec{record: record, directory: directory}
			o.effort = record.Effort
			o.profile = record.Profile
		})
	if err != nil {
		return Session{}, err
	}
	// The conversation now lives in the new process: drop the stopped copy.
	_ = m.forget(projectID, id)
	return started, nil
}

// claudeConversationSaved looks for the conversation file Claude keeps under
// its own folder. Only the validated id is used to build the pattern.
func claudeConversationSaved(id string) bool {
	if !agentSessionPattern.MatchString(id) {
		return false
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	found, err := filepath.Glob(filepath.Join(home, ".claude", "projects", "*", id+".jsonl"))
	return err == nil && len(found) > 0
}
