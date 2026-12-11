package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/filemerge"
)

const (
	modelAssignmentsFile    = "model-assignments.json"
	modelAssignmentsVersion = 1
	maxModelAssignmentsSize = 8 << 10
	modelAssignmentsStart   = "<!-- active-stack:sdd-model-assignments -->"
	modelAssignmentsEnd     = "<!-- /active-stack:sdd-model-assignments -->"
)

var (
	ErrModelAssignment        = errors.New("invalid phase model assignment")
	ErrModelAssignmentChanged = errors.New("phase model assignments changed since review")
	modelPhases               = []string{"orchestrator", "explore", "propose", "apply", "verify", "archive", "default"}
	claudeAliases             = []string{"haiku", "sonnet", "opus", "fable"}
	modelPreferencesMu        sync.Mutex
)

type ModelAssignmentPhase struct {
	Phase   string `json:"phase"`
	Default string `json:"defaultModel"`
}

type ModelAssignmentsView struct {
	Phases    []ModelAssignmentPhase `json:"phases"`
	Aliases   []string               `json:"aliases"`
	Overrides map[string]string      `json:"overrides"`
}

type modelAssignmentsFileV1 struct {
	Version   int               `json:"version"`
	Overrides map[string]string `json:"overrides"`
}

type ModelAssignmentSave struct {
	BackupID string `json:"backupId"`
	Changed  bool   `json:"changed"`
}

// ClaudeModelAliases returns the stable supported CLI aliases.
func ClaudeModelAliases() []string {
	return slices.Clone(claudeAliases)
}

// validateModelAssignments accepts only Claude's stable aliases (claudeAliases,
// see ClaudeModelAliases) for the SDD phases, never full model ids, even though
// the chat can offer the ids the Claude CLI reports.
func validateModelAssignments(assignments map[string]string) error {
	for phase, alias := range assignments {
		if !slices.Contains(modelPhases, phase) || !slices.Contains(claudeAliases, alias) {
			return fmt.Errorf("%w for phase %q", ErrModelAssignment, phase)
		}
	}
	return nil
}

// LoadModelAssignments only reads the app's preference file in the supplied
// home. Missing preferences leave the embedded defaults intact.
func LoadModelAssignments(home string) (map[string]string, error) {
	if home == "" {
		return nil, ErrModelAssignment
	}
	root, err := os.OpenRoot(home)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	dir, err := root.Lstat(".active-stack")
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	if !dir.IsDir() {
		return nil, fmt.Errorf("%w: preference directory is not a real directory", ErrModelAssignment)
	}
	name := filepath.Join(".active-stack", modelAssignmentsFile)
	info, err := root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxModelAssignmentsSize {
		return nil, fmt.Errorf("%w: invalid preference file", ErrModelAssignment)
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, fmt.Errorf("%w: preference file changed", ErrModelAssignment)
	}
	raw, err := io.ReadAll(io.LimitReader(file, maxModelAssignmentsSize+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxModelAssignmentsSize {
		return nil, ErrModelAssignment
	}
	var document modelAssignmentsFileV1
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&document); err != nil || decoder.Decode(new(any)) != io.EOF ||
		document.Version != modelAssignmentsVersion || document.Overrides == nil {
		return nil, fmt.Errorf("%w: invalid schema", ErrModelAssignment)
	}
	if err := validateModelAssignments(document.Overrides); err != nil {
		return nil, err
	}
	return document.Overrides, nil
}

// SaveModelAssignments snapshots the previous preference through the GUI
// backup store before atomically publishing the new document.
func SaveModelAssignments(home string, assignments map[string]string) (ModelAssignmentSave, error) {
	return saveModelAssignments(home, assignments, nil)
}

// SaveModelAssignmentsIfCurrent saves only if the choices reviewed by the
// caller still match the persisted choices.
func SaveModelAssignmentsIfCurrent(home string, assignments, reviewed map[string]string) (ModelAssignmentSave, error) {
	if reviewed == nil {
		return ModelAssignmentSave{}, ErrModelAssignment
	}
	return saveModelAssignments(home, assignments, reviewed)
}

func saveModelAssignments(home string, assignments, reviewed map[string]string) (ModelAssignmentSave, error) {
	if !filepath.IsAbs(home) {
		return ModelAssignmentSave{}, ErrModelAssignment
	}
	if err := validateModelAssignments(assignments); err != nil {
		return ModelAssignmentSave{}, err
	}
	modelPreferencesMu.Lock()
	defer modelPreferencesMu.Unlock()
	home = filepath.Clean(home)
	old, err := LoadModelAssignments(home)
	if err != nil {
		return ModelAssignmentSave{}, err
	}
	if reviewed != nil && !maps.Equal(old, reviewed) {
		return ModelAssignmentSave{}, ErrModelAssignmentChanged
	}
	if maps.Equal(old, assignments) {
		return ModelAssignmentSave{}, nil
	}
	if assignments == nil {
		assignments = map[string]string{}
	}
	raw, err := json.MarshalIndent(modelAssignmentsFileV1{Version: modelAssignmentsVersion, Overrides: assignments}, "", "  ")
	if err != nil {
		return ModelAssignmentSave{}, err
	}
	path := filepath.Join(home, ".active-stack", modelAssignmentsFile)
	restorePoint, err := backup.NewOperations(home).Create([]string{path}, "Before changing Claude phase model preferences")
	if err != nil {
		return ModelAssignmentSave{}, err
	}
	written, err := filemerge.WriteFileAtomicPreservingParent(path, append(raw, '\n'), 0o600)
	return ModelAssignmentSave{BackupID: restorePoint.ID, Changed: written.Changed}, err
}

func ReadModelAssignmentsView(home string) (ModelAssignmentsView, error) {
	choices, err := LoadModelAssignments(home)
	if err != nil {
		return ModelAssignmentsView{}, err
	}
	base, err := loadVariant("claude")
	if err != nil {
		return ModelAssignmentsView{}, err
	}
	start, end, err := modelSectionBounds(base)
	if err != nil {
		return ModelAssignmentsView{}, err
	}
	defaults := make(map[string]string)
	for _, line := range strings.Split(base[start:end], "\n") {
		parts, phase := assignmentRow(line)
		if phase != "" {
			defaults[phase] = strings.TrimSpace(parts[2])
		}
	}
	view := ModelAssignmentsView{Aliases: ClaudeModelAliases(), Overrides: choices}
	for _, phase := range modelPhases {
		value := defaults[phase]
		if value == "" && phase == "verify" {
			value = choices["default"]
			if value == "" {
				value = defaults["default"]
			}
		}
		if value == "" {
			return ModelAssignmentsView{}, fmt.Errorf("missing model assignment row %q", phase)
		}
		view.Phases = append(view.Phases, ModelAssignmentPhase{Phase: phase, Default: value})
	}
	return view, nil
}

func modelSectionBounds(markdown string) (int, int, error) {
	start := strings.Index(markdown, modelAssignmentsStart)
	if start < 0 {
		return 0, 0, errors.New("missing model assignments section")
	}
	start += len(modelAssignmentsStart)
	end := strings.Index(markdown[start:], modelAssignmentsEnd)
	if end < 0 {
		return 0, 0, errors.New("unterminated model assignments section")
	}
	return start, start + end, nil
}

func assignmentRow(line string) ([]string, string) {
	parts := strings.SplitN(line, "|", 5)
	if len(parts) != 5 || strings.TrimSpace(parts[0]) != "" {
		return nil, ""
	}
	phase := strings.TrimSpace(parts[1])
	if !slices.Contains(modelPhases, phase) {
		return nil, ""
	}
	return parts, phase
}

func applyModelTable(markdown string, choices map[string]string) (string, error) {
	lines := strings.Split(markdown, "\n")
	found := make(map[string]bool)
	archive := -1
	for i, line := range lines {
		parts, phase := assignmentRow(line)
		if phase == "" {
			continue
		}
		found[phase] = true
		if phase == "archive" {
			archive = i
		}
		if alias, ok := choices[phase]; ok {
			parts[2] = " " + alias + " "
			lines[i] = strings.Join(parts, "|")
		}
	}
	if verify, ok := choices["verify"]; ok && !found["verify"] && archive >= 0 {
		lines = slices.Insert(lines, archive, "| verify | "+verify+" | Delegated review |")
		found["verify"] = true
	}
	for phase := range choices {
		if !found[phase] {
			return "", fmt.Errorf("missing model assignment row %q", phase)
		}
	}
	return strings.Join(lines, "\n"), nil
}

func composeWithModelAssignments(toggles []string, variant string, choices map[string]string) (string, error) {
	composed, err := Compose(toggles, variant)
	if err != nil || len(choices) == 0 {
		return composed, err
	}
	start, end, err := modelSectionBounds(composed)
	if err != nil {
		return "", err
	}
	table, err := applyModelTable(composed[start:end], choices)
	if err != nil {
		return "", err
	}
	return composed[:start] + table + composed[end:], nil
}
