package session

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

type startOption func(*startOptions)

type startOptions struct{ resume *resumeSpec }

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
	owned := filepath.Join(base, record.ID)
	if filepath.Clean(record.Directory) != filepath.Clean(owned) {
		return "", ErrUnavailable
	}
	if info, err := os.Stat(owned); err != nil || !info.IsDir() {
		return "", ErrUnavailable
	}
	return owned, nil
}

// Resume relaunches a stopped Claude terminal with the same conversation
// (claude --resume), in the same folder. The old tab is replaced and keeps its
// number. It does not keep any process alive across GUI restarts.
func (m *Manager) Resume(projectID, id string, size Size) (Session, error) {
	if !historyID(projectID) || !historyID(id) {
		return Session{}, ErrInvalid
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
	if record.Agent != claudeAgentID || !agentSessionPattern.MatchString(record.AgentSessionID) {
		return Session{}, ErrInvalid
	}
	directory, err := m.resumeDirectory(projectID, record)
	if err != nil {
		return Session{}, err
	}
	args := []string{"--resume", record.AgentSessionID}
	if record.Model != "" && validSessionModel(record.Agent, record.Model) {
		args = slices.Concat(args, []string{"--model", record.Model})
	}
	item := record.WorkItem
	var workItem *WorkItem
	if item.ID != "" {
		workItem = &item
	}
	started, err := m.start(projectID, record.Agent, record.Mode, args, DirectoryCurrent, false, size, workItem, record.Model, false,
		func(o *startOptions) { o.resume = &resumeSpec{record: record, directory: directory} })
	if err != nil {
		return Session{}, err
	}
	// The conversation now lives in the new process: drop the stopped copy.
	_ = m.forget(projectID, id)
	return started, nil
}
