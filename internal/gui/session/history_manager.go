package session

import (
	"errors"
	"os"
)

func (m *Manager) forget(projectID, id string) error {
	if !historyID(projectID) || !historyID(id) {
		return ErrInvalid
	}
	s := m.get(id)
	if s != nil {
		if s.info.ProjectID != projectID {
			return ErrNotFound
		}
		_ = s.proc.Close()
		// Wait for the output reader to stop writing captured bytes before deleting them.
		<-s.done
	}
	if m.store != nil {
		if err := m.store.forget(projectID, id); err != nil && (s == nil || !errors.Is(err, ErrNotFound)) {
			return err
		}
	} else if s == nil {
		return ErrNotFound
	}
	m.mu.Lock()
	delete(m.sessions, id)
	m.mu.Unlock()
	return nil
}

func (m *Manager) outputForProject(projectID, id string, offset uint64) (Output, error) {
	if active := m.get(id); active != nil && projectID != "" && active.info.ProjectID != projectID {
		return Output{}, ErrNotFound
	}
	out, err := m.Output(id, offset)
	if !errors.Is(err, ErrNotFound) || m.store == nil || projectID == "" {
		return out, err
	}
	root, err := m.resolver.OpenProject(projectID)
	if err != nil {
		return Output{}, ErrNotFound
	}
	root.Close()
	data, err := m.store.Read(projectID, id)
	if errors.Is(err, os.ErrNotExist) {
		return Output{}, ErrNotFound
	}
	if err != nil {
		return Output{}, ErrUnavailable
	}
	total := uint64(len(data))
	if offset > total {
		return Output{}, ErrInvalid
	}
	end := min(total, offset+maxChunk)
	return Output{Data: append([]byte{}, data[offset:end]...), Offset: end, Running: end < total}, nil
}

func (m *Manager) writeContentPolicy(projectID string, enabled, erase bool) error {
	if m.store == nil {
		return ErrUnavailable
	}
	root, err := m.resolver.OpenProject(projectID)
	if err != nil {
		return ErrUnavailable
	}
	root.Close()
	if erase {
		return m.store.Erase(projectID)
	}
	return m.store.SetEnabled(projectID, enabled)
}
