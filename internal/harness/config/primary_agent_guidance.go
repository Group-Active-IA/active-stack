package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/Group-Active-IA/active-stack/internal/filemerge"
)

// La guía de entrega llega a un agente de tipo "primary agent" (OpenCode) como
// un archivo propio referenciado desde `instructions`. No va en AGENTS.md:
// OpenCode carga un solo archivo global y crearlo ocultaría ~/.claude/CLAUDE.md.

// GuidancePath is the installer-owned guidance file that sits next to the
// settings file.
func GuidancePath(settingsPath string) string {
	return filepath.Join(filepath.Dir(settingsPath), "active-stack", "delivery.md")
}

// guidanceEntry is how the settings file refers to GuidancePath. A project
// config (<root>/.opencode/opencode.json) uses a path relative to the project,
// so it keeps working in another clone.
func guidanceEntry(settingsPath string) string {
	if filepath.Base(filepath.Dir(settingsPath)) == ".opencode" {
		return ".opencode/active-stack/delivery.md"
	}
	return filepath.ToSlash(GuidancePath(settingsPath))
}

func guidanceDocument() string {
	return joinBlocks(claudeDeliveryGuidance, workflowGuidance, deliveryAccounting)
}

// instructionsList reads the `instructions` array of a settings document. ok is
// false when the key holds something the installer must not rewrite.
func instructionsList(settings []byte) (list []any, ok bool) {
	normalized, err := filemerge.MergeJSONObjects(settings, []byte("{}"))
	if err != nil {
		return nil, false
	}
	var root map[string]any
	if err := json.Unmarshal(normalized, &root); err != nil {
		return nil, false
	}
	value, present := root["instructions"]
	if !present {
		return nil, true
	}
	list, ok = value.([]any)
	return list, ok
}

// GuidanceRegistrations counts the references to the guidance file in the
// settings file.
func GuidanceRegistrations(settingsPath string) (int, error) {
	raw, err := os.ReadFile(settingsPath)
	if err != nil {
		return 0, err
	}
	list, ok := instructionsList(raw)
	if !ok {
		return 0, fmt.Errorf("instructions in %q is not a list", settingsPath)
	}
	entry, count := guidanceEntry(settingsPath), 0
	for _, value := range list {
		if value == entry {
			count++
		}
	}
	return count, nil
}

// RemoveDeliveryGuidance drops the installer's entry from `instructions` and
// deletes the guidance file. The person's entries stay. A settings file that
// cannot be parsed is left untouched, together with the guidance file.
func RemoveDeliveryGuidance(settingsPath string) error {
	if settingsPath == "" {
		return nil
	}
	raw, err := os.ReadFile(settingsPath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read settings file %q: %w", settingsPath, err)
	}
	if err == nil {
		var root map[string]any
		if json.Unmarshal(raw, &root) != nil {
			return nil
		}
		if list, ok := root["instructions"].([]any); ok {
			entry := guidanceEntry(settingsPath)
			kept := slices.DeleteFunc(slices.Clone(list), func(v any) bool { return v == entry })
			if len(kept) != len(list) {
				root["instructions"] = kept
				if len(kept) == 0 {
					delete(root, "instructions")
				}
				encoded, err := json.MarshalIndent(root, "", "  ")
				if err != nil {
					return fmt.Errorf("marshal settings %q: %w", settingsPath, err)
				}
				if _, err := filemerge.WriteFileAtomic(settingsPath, append(encoded, '\n'), FileModeOr(settingsPath, 0o644)); err != nil {
					return fmt.Errorf("write %q: %w", settingsPath, err)
				}
			}
		}
	}
	path := GuidancePath(settingsPath)
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove %q: %w", path, err)
	}
	_ = os.Remove(filepath.Dir(path)) // only succeeds when empty
	return nil
}
