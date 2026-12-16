package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/Group-Active-IA/active-stack/internal/filemerge"
)

// primaryAgentDescription is the human-facing label shown for the orchestrator
// in the host TUI's agent picker. Kept constant so re-installs stay idempotent.
const primaryAgentDescription = "JR Stack SDD Orchestrator — coordina sub-agentes; nunca ejecuta trabajo inline."

// primaryAgentEntry is the fixed schema written under agent.<id> in the
// settings JSON for a primary-agent config harness. mode:primary is what makes
// the host TUI expose it as a tab-able agent.
type primaryAgentEntry struct {
	Mode        string          `json:"mode"`
	Description string          `json:"description"`
	Prompt      string          `json:"prompt"`
	Tools       map[string]bool `json:"tools"`
}

// InjectPrimaryAgent registers the composed orchestrator block as a primary
// agent inside the settings JSON at settingsPath, delivers the guidance that
// every agent must see through `instructions`, and purges any stale copy of the
// same section from the instructions file at instrPath.
//
// Why both files: agents like OpenCode only treat a block as a tab-able primary
// agent when it lives under agent.<id> in opencode.json. Injecting it into the
// shared AGENTS.md instead leaks the orchestrator into every agent (plan/build)
// and registers no new tab. So this path WRITES to the settings JSON and CLEANS
// the instructions file of any orchestrator section a previous (buggy) install
// may have left behind.
//
// Flow:
//  1. Empty settingsPath → skip (no-op, no error).
//  2. Compute every new content before touching disk.
//  3. If something changes, back up all affected files in ONE snapshot (a
//     second snapshot in the same directory would replace the first).
//  4. Write atomically only the files whose content differs.
func InjectPrimaryAgent(agentID, composed, instrPath, settingsPath, snapshotDir string) (InjectResult, error) {
	if settingsPath == "" {
		return InjectResult{}, nil
	}

	// Purge the orchestrator + stale sections from the instructions file so it
	// no longer leaks into every agent.
	var paths []string
	instrBefore, instrAfter, err := purgedInstructions(instrPath, agentID)
	if err != nil {
		return InjectResult{}, err
	}
	instrChanged := instrAfter != instrBefore
	if instrChanged {
		paths = append(paths, instrPath)
	}

	// The overlay { "agent": { "<id>": { … } } }. json.Marshal handles all
	// escaping of the composed markdown into a JSON string.
	overlayMap := map[string]any{"agent": map[string]any{agentID: primaryAgentEntry{
		Mode:        "primary",
		Description: primaryAgentDescription,
		Prompt:      composed,
		Tools:       map[string]bool{"read": true, "write": true, "edit": true, "bash": true},
	}}}

	base := readFileBytesOrNil(settingsPath)
	var warnings []string
	if list, ok := instructionsList(base); ok {
		if entry := guidanceEntry(settingsPath); !slices.Contains(list, any(entry)) {
			overlayMap["instructions"] = append(list, entry)
		}
	} else {
		warnings = append(warnings, fmt.Sprintf("instructions in %s is not a list: the delivery guidance was not registered", settingsPath))
	}

	overlay, err := json.Marshal(overlayMap)
	if err != nil {
		return InjectResult{}, fmt.Errorf("marshal primary agent overlay: %w", err)
	}
	// Deep-merge preserves all existing user config.
	merged, err := filemerge.MergeJSONObjects(base, overlay)
	if err != nil {
		return InjectResult{}, fmt.Errorf("merge primary agent into %q: %w", settingsPath, err)
	}

	guidancePath, guidance := GuidancePath(settingsPath), []byte(guidanceDocument())
	settingsChanged := !bytes.Equal(base, merged)
	guidanceChanged := !bytes.Equal(readFileBytesOrNil(guidancePath), guidance)
	if !instrChanged && !settingsChanged && !guidanceChanged {
		return InjectResult{Warnings: warnings}, nil
	}

	// The guidance path is listed even when it does not exist yet, so a restore
	// removes it.
	paths = append(paths, settingsPath, guidancePath)
	if err := SnapshotterCreate(snapshotDir, paths); err != nil {
		return InjectResult{}, fmt.Errorf("backup before injection into %q: %w", settingsPath, err)
	}

	if instrChanged {
		if _, err := filemerge.WriteFileAtomic(instrPath, []byte(instrAfter), 0o644); err != nil {
			return InjectResult{}, fmt.Errorf("write %q: %w", instrPath, err)
		}
	}
	if guidanceChanged {
		if _, err := filemerge.WriteFileAtomic(guidancePath, guidance, 0o644); err != nil {
			return InjectResult{}, fmt.Errorf("write %q: %w", guidancePath, err)
		}
	}
	wr, err := filemerge.WriteFileAtomic(settingsPath, merged, 0o644)
	if err != nil {
		return InjectResult{}, fmt.Errorf("write %q: %w", settingsPath, err)
	}

	return InjectResult{Changed: wr.Changed || guidanceChanged || instrChanged, Created: wr.Created, Warnings: warnings}, nil
}

// purgedInstructions returns the instructions file as it is and as it should be
// without the named orchestrator section and any stale active-stack sections
// from older layouts. Both are empty when the file does not exist.
func purgedInstructions(instrPath, sectionID string) (before, after string, err error) {
	if instrPath == "" {
		return "", "", nil
	}
	existing, err := os.ReadFile(instrPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", nil
		}
		return "", "", fmt.Errorf("read instructions %q: %w", instrPath, err)
	}
	updated := filemerge.InjectMarkdownSection(string(existing), sectionID, "")
	return string(existing), PurgeStaleSections(updated), nil
}

// readFileBytesOrNil reads a file's bytes, returning nil if it does not exist.
func readFileBytesOrNil(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return data
}
