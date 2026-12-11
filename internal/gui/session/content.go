package session

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const maxSavedOutput = 256 << 10

// ContentStore confines terminal history to the selected Active Stack profile.
// Project directories contain neither the consent marker nor session history.
type ContentStore struct {
	home string
	mu   sync.Mutex
}

func NewContentStore(home string) *ContentStore { return &ContentStore{home: home} }

func historyID(id string) bool {
	if len(id) != 32 || strings.ToLower(id) != id {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func (s *ContentStore) project(id string, create bool) (*os.Root, error) {
	return guiProjectProfileRoot(s.home, "session-history", id, create)
}

func guiProjectProfileRoot(profile, directory, id string, create bool) (*os.Root, error) {
	if !historyID(id) || !filepath.IsAbs(profile) {
		return nil, ErrInvalid
	}
	home, err := os.OpenRoot(profile)
	if err != nil {
		return nil, err
	}
	defer home.Close()
	path := ""
	for _, part := range []string{".active-stack", "gui", directory, id} {
		path = filepath.Join(path, part)
		if create {
			if err := home.Mkdir(path, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
				return nil, err
			}
		}
		info, err := home.Lstat(path)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			return nil, ErrUnavailable
		}
	}
	return home.OpenRoot(path)
}

func hasCapture(root *os.Root) bool {
	info, err := root.Lstat("capture")
	return err == nil && info.Mode().IsRegular()
}

func (s *ContentStore) Enabled(projectID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := s.project(projectID, false)
	if err != nil {
		return false
	}
	defer root.Close()
	return hasCapture(root)
}

func (s *ContentStore) SetEnabled(projectID string, enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := s.project(projectID, enabled)
	if !enabled && errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer root.Close()
	if !enabled {
		return removeOwned(root, "capture")
	}
	if hasCapture(root) {
		return nil
	}
	f, err := root.OpenFile("capture", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	return f.Close()
}

func (s *ContentStore) Record(info Session) error {
	if !historyID(info.ID) {
		return ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := s.project(info.ProjectID, true)
	if err != nil {
		return err
	}
	defer root.Close()
	info.Running = false
	info.Archived = true

	f, err := root.OpenFile(info.ID+".json", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	writeErr := json.NewEncoder(f).Encode(info)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		_ = root.Remove(info.ID + ".json")
	}
	return errors.Join(writeErr, closeErr)
}

func (s *ContentStore) List(projectID string) []Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Session{}
	root, err := s.project(projectID, false)
	if err != nil {
		return out
	}
	defer root.Close()
	files, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return out
	}
	for _, file := range files {
		id, ok := strings.CutSuffix(file.Name(), ".json")
		if !ok || !historyID(id) {
			continue
		}
		if info, err := readHistoryRecord(root, projectID, id); err == nil {
			out = append(out, info)
		}
	}
	return out
}

func readHistoryRecord(root *os.Root, projectID, id string) (Session, error) {
	var info Session
	raw, err := readOwned(root, id+".json", 16<<10)
	if err != nil {
		return info, err
	}
	if json.Unmarshal(raw, &info) != nil || info.ID != id || info.ProjectID != projectID {
		return Session{}, ErrUnavailable
	}
	info.Archived = true
	info.Running = false
	return info, nil
}

func (s *ContentStore) Append(projectID, id string, chunk []byte) error {
	if !historyID(id) {
		return ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := s.project(projectID, false)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer root.Close()
	if !hasCapture(root) {
		return nil
	}
	name := id + ".tty"
	info, err := root.Lstat(name)
	var size int64
	flags := os.O_WRONLY | os.O_APPEND
	switch {
	case errors.Is(err, os.ErrNotExist):
		flags |= os.O_CREATE | os.O_EXCL
	case err != nil:
		return err
	case !info.Mode().IsRegular():
		return ErrUnavailable
	default:
		size = info.Size()
	}
	remaining := maxSavedOutput - size
	if remaining <= 0 {
		return nil
	}
	f, err := root.OpenFile(name, flags, 0o600)
	if err != nil {
		return err
	}
	actual, err := f.Stat()
	if err != nil || !actual.Mode().IsRegular() || (info != nil && !os.SameFile(info, actual)) {
		_ = f.Close()
		return ErrUnavailable
	}
	_, writeErr := f.Write(chunk[:min(len(chunk), int(remaining))])
	return errors.Join(writeErr, f.Close())
}

func (s *ContentStore) Read(projectID, id string) ([]byte, error) {
	if !historyID(id) {
		return nil, ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := s.project(projectID, false)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if _, err := readHistoryRecord(root, projectID, id); err != nil {
		return nil, err
	}
	data, err := readOwned(root, id+".tty", maxSavedOutput)
	if errors.Is(err, os.ErrNotExist) {
		return []byte{}, nil
	}
	return data, err
}

// forget removes one session record and its saved output, retaining capture settings.
func (s *ContentStore) forget(projectID, id string) error {
	if !historyID(id) {
		return ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := s.project(projectID, false)
	if errors.Is(err, os.ErrNotExist) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	defer root.Close()
	found := false
	// Keep the metadata visible if its saved output cannot be removed yet.
	for _, name := range []string{id + ".tty", id + ".json"} {
		info, err := root.Lstat(name)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if info.IsDir() {
			return ErrUnavailable
		}
		if err := removeOwned(root, name); err != nil {
			return err
		}
		found = true
	}
	if !found {
		return ErrNotFound
	}
	return nil
}

// Erase disables capture and deletes stored output, retaining the metadata.
func (s *ContentStore) Erase(projectID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := s.project(projectID, false)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer root.Close()
	if err := removeOwned(root, "capture"); err != nil {
		return err
	}
	files, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return err
	}
	for _, file := range files {
		if id, ok := strings.CutSuffix(file.Name(), ".tty"); ok && historyID(id) {
			if err := removeOwned(root, file.Name()); err != nil {
				return err
			}
		}
	}
	return nil
}

func readOwned(root *os.Root, name string, limit int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, ErrUnavailable
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		return nil, ErrUnavailable
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(data)) > limit {
		return nil, ErrUnavailable
	}
	return data, err
}

func removeOwned(root *os.Root, name string) error {
	if err := root.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
