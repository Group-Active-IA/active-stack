package preferences

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/filemerge"
)

const (
	projectName     = ".active-stack/gui-project-chat.json"
	maxProjectFile  = 64 << 10
	maxProjectIDLen = 128
	maxProjects     = 256
)

// ProjectChat is what the person decided about chats in one project. Hooks nil
// means the default, which is on: the chat runs the repository's hooks and the
// local settings as Claude desktop does. HooksConfirmed records that the person
// accepted that once for this project.
type ProjectChat struct {
	Hooks          *bool `json:"hooks,omitempty"`
	HooksConfirmed bool  `json:"hooksConfirmed,omitempty"`
}

// HooksEnabled applies the default (on) when the person never chose.
func (p ProjectChat) HooksEnabled() bool { return p.Hooks == nil || *p.Hooks }

type projectDocument struct {
	Version  int                    `json:"version"`
	Projects map[string]ProjectChat `json:"projects"`
}

func validProjectID(id string) bool {
	return id != "" && len(id) <= maxProjectIDLen && utf8.ValidString(id) && !bytes.ContainsFunc([]byte(id), func(r rune) bool { return r < 0x20 || r == 0x7f })
}

func (s *Store) loadProjects() (projectDocument, error) {
	empty := projectDocument{Version: 1, Projects: map[string]ProjectChat{}}
	if s == nil || !filepath.IsAbs(s.home) {
		return empty, ErrInvalid
	}
	root, err := os.OpenRoot(s.home)
	if err != nil {
		return empty, err
	}
	defer root.Close()
	info, err := root.Lstat(projectName)
	if errors.Is(err, fs.ErrNotExist) {
		return empty, nil
	}
	if err != nil {
		return empty, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxProjectFile {
		return empty, ErrInvalid
	}
	file, err := root.Open(projectName)
	if err != nil {
		return empty, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, maxProjectFile+1))
	if err != nil {
		return empty, err
	}
	var doc projectDocument
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if len(raw) > maxProjectFile || dec.Decode(&doc) != nil || dec.Decode(new(any)) != io.EOF || doc.Version != 1 {
		return empty, ErrInvalid
	}
	if doc.Projects == nil {
		doc.Projects = map[string]ProjectChat{}
	}
	return doc, nil
}

// ProjectChat returns the project's chat choices. A store that cannot be read
// returns the default together with the error, and the caller decides.
func (s *Store) ProjectChat(projectID string) (ProjectChat, error) {
	if s == nil {
		return ProjectChat{}, ErrInvalid
	}
	doc, err := s.loadProjects()
	if err != nil {
		return ProjectChat{}, err
	}
	return doc.Projects[projectID], nil
}

// SaveProjectChat stores the project's chat choices, after a restore point.
func (s *Store) SaveProjectChat(projectID string, value ProjectChat) error {
	if s == nil || !validProjectID(projectID) {
		return ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	doc, err := s.loadProjects()
	if err != nil {
		return err
	}
	if _, known := doc.Projects[projectID]; !known && len(doc.Projects) >= maxProjects {
		return ErrInvalid
	}
	doc.Projects[projectID] = value
	payload, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	target := filepath.Join(s.home, projectName)
	if _, err := backup.NewOperations(s.home).Create([]string{target}, "Before changing Active Stack GUI project chat preferences"); err != nil {
		return err
	}
	_, err = filemerge.WriteFileAtomicPreservingParent(target, append(payload, '\n'), 0600)
	return err
}
