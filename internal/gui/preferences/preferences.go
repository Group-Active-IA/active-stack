package preferences

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/filemerge"
	"github.com/Group-Active-IA/active-stack/internal/harness/config"
)

const (
	name    = ".active-stack/gui-preferences.json"
	maxSize = 4096
)

var ErrInvalid = errors.New("invalid GUI preferences")

type Values struct {
	Agent string `json:"agent"`
	Model string `json:"model"`
}

type document struct {
	Version int `json:"version"`
	Values
}

type Store struct {
	home   string
	agents []string
	mu     sync.Mutex
}

func New(home string, agents []string) *Store {
	return &Store{home: home, agents: slices.Clone(agents)}
}

var reported = struct {
	sync.RWMutex
	models map[string][]string
	names  map[string]map[string]string
}{models: map[string][]string{}, names: map[string]map[string]string{}}

// ReportModels records the models an installed agent says it offers.
func ReportModels(agent string, models []string, names map[string]string) {
	reported.Lock()
	defer reported.Unlock()
	reported.models[agent] = slices.Clone(models)
	reported.names[agent] = maps.Clone(names)
}

// ModelNames maps each reported model to the name the agent shows for it.
func ModelNames(agent string) map[string]string {
	reported.RLock()
	defer reported.RUnlock()
	return maps.Clone(reported.names[agent])
}

// Models lists what the agent reported; before it does, the CLI's stable aliases.
func Models(agent string) []string {
	reported.RLock()
	defer reported.RUnlock()
	if models := reported.models[agent]; len(models) != 0 {
		return slices.Clone(models)
	}
	if agent == "claude" {
		return config.ClaudeModelAliases()
	}
	return []string{}
}

// modelsReported says whether the agent already sent its real list. Until then
// only the stable aliases are known, so a model chosen from an earlier list
// cannot be judged yet.
func modelsReported(agent string) bool {
	reported.RLock()
	defer reported.RUnlock()
	return len(reported.models[agent]) != 0
}

// Efforts lists the reasoning levels the official Claude CLI accepts for --effort.
func Efforts(agent string) []string {
	if agent == "claude" {
		return []string{"low", "medium", "high", "xhigh", "max"}
	}
	return []string{}
}

func (s *Store) validate(values Values) error {
	if (values.Agent != "" && !slices.Contains(s.agents, values.Agent)) ||
		(values.Model != "" && !slices.Contains(Models(values.Agent), values.Model)) {
		return ErrInvalid
	}
	return nil
}

// loadStored reads the file as it is, without the model Claude keeps in its settings.
func (s *Store) loadStored() (Values, error) {
	if !filepath.IsAbs(s.home) {
		return Values{}, ErrInvalid
	}
	root, err := os.OpenRoot(s.home)
	if err != nil {
		return Values{}, err
	}
	defer root.Close()
	dir, err := root.Lstat(".active-stack")
	if errors.Is(err, fs.ErrNotExist) {
		return Values{}, nil
	}
	if err != nil {
		return Values{}, err
	}
	if !dir.IsDir() {
		return Values{}, ErrInvalid
	}
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return Values{}, nil
	}
	if err != nil {
		return Values{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxSize {
		return Values{}, ErrInvalid
	}
	file, err := root.Open(name)
	if err != nil {
		return Values{}, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return Values{}, ErrInvalid
	}
	raw, err := io.ReadAll(io.LimitReader(file, maxSize+1))
	if err != nil {
		return Values{}, err
	}
	var doc document
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if len(raw) > maxSize || dec.Decode(&doc) != nil || dec.Decode(new(any)) != io.EOF || doc.Version != 1 {
		return Values{}, ErrInvalid
	}
	return doc.Values, nil
}

func (s *Store) Load() (Values, error) {
	values, err := s.loadStored()
	if err != nil {
		return Values{}, err
	}
	if values.Agent == "claude" {
		// Claude's default model is the one in its own settings, not a copy here.
		values.Model = claudeModel(s.home)
	}
	if values.Model != "" && !slices.Contains(Models(values.Agent), values.Model) {
		if !modelsReported(values.Agent) {
			// The real list has not arrived (or the CLI failed): keep what was
			// saved, so saving the screen meanwhile does not lose it.
			return values, s.validate(Values{Agent: values.Agent})
		}
		// The agent no longer offers this model: use its default instead of
		// failing the whole settings screen.
		values.Model = ""
	}
	return values, s.validate(values)
}

func (s *Store) Save(values Values) error {
	if err := s.validate(values); err != nil {
		// Saving again a model that is still waiting for the agent's list is not a change.
		if stored, loadErr := s.Load(); loadErr != nil || stored != values {
			return err
		}
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prev, err := s.Load()
	if err != nil || prev == values {
		return err
	}
	stored := values
	if values.Agent == "claude" {
		// The model goes to Claude's settings (with a backup); this file keeps only the agent.
		// Coming from another agent the screen never showed Claude's real model,
		// so an empty value there is not a choice: leave the settings alone.
		unseen := values.Model == "" && prev.Agent != "claude"
		if !unseen && values.Model != claudeModel(s.home) {
			if err := setClaudeModel(s.home, values.Model); err != nil {
				return err
			}
		}
		stored.Model = ""
		if prevStored, err := s.loadStored(); err == nil && prevStored == stored {
			return nil
		}
	}
	payload, err := json.MarshalIndent(document{Version: 1, Values: stored}, "", "  ")
	if err != nil {
		return err
	}
	target := filepath.Join(s.home, name)
	if _, err := backup.NewOperations(s.home).Create([]string{target}, "Before changing Active Stack GUI session preferences"); err != nil {
		return err
	}
	_, err = filemerge.WriteFileAtomicPreservingParent(target, append(payload, '\n'), 0600)
	return err
}

// Model returns the GUI default only for the associated agent. A corrupt or
// unavailable preference leaves the program's native defaults in effect.
// Claude reads its default model from its own settings, so nothing is passed.
func (s *Store) Model(agent string) string {
	if s == nil || agent == "claude" {
		return ""
	}
	values, err := s.Load()
	if err != nil || values.Agent != agent || !slices.Contains(Models(agent), values.Model) {
		// A model the agent has not confirmed yet is not passed to it: the chat
		// starts with the default meanwhile.
		return ""
	}
	return values.Model
}
