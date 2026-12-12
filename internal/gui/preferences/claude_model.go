package preferences

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/filemerge"
	"github.com/Group-Active-IA/active-stack/internal/jsonedit"
)

// The default model of Claude lives in Claude Code's own user settings, the
// same file its /model command changes. The panel reads and writes it there
// instead of keeping a second default of its own, so the panel, the terminal
// and any other Claude Code session agree.

const maxClaudeSettings = 1 << 20

// claudeSettingsPath is <CLAUDE_CONFIG_DIR or ~/.claude>/settings.json.
func claudeSettingsPath(home string) string {
	if dir := os.Getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		return filepath.Join(dir, "settings.json")
	}
	return filepath.Join(home, ".claude", "settings.json")
}

// readClaudeSettings returns the file, nil when it does not exist, or an error
// when it is not a regular file or is too big to be a settings file.
func readClaudeSettings(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxClaudeSettings {
		return nil, ErrInvalid
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(io.LimitReader(file, maxClaudeSettings+1))
}

// claudeModel is the "model" of Claude's user settings, or "" when there is
// none or the file cannot be read.
func claudeModel(home string) string {
	src, err := readClaudeSettings(claudeSettingsPath(home))
	if err != nil || len(bytes.TrimSpace(src)) == 0 {
		return ""
	}
	var settings struct {
		Model string `json:"model"`
	}
	if json.Unmarshal(src, &settings) != nil {
		return ""
	}
	return settings.Model
}

// setClaudeModel writes "model" into Claude's user settings, or removes it when
// model is "" (Claude then uses the account's default). Only that member
// changes: the rest of the file stays byte for byte. A copy is saved first.
func setClaudeModel(home, model string) error {
	path := claudeSettingsPath(home)
	src, err := readClaudeSettings(path)
	if err != nil {
		return err
	}
	var out []byte
	if len(bytes.TrimSpace(src)) == 0 {
		if model == "" {
			return nil
		}
		value, _ := json.Marshal(model)
		out = []byte("{\n  \"model\": " + string(value) + "\n}\n")
	} else {
		root, err := jsonedit.RootSpan(src)
		if err != nil {
			return err
		}
		members, err := jsonedit.ParseObject(src, root)
		if err != nil {
			return err
		}
		i, found := jsonedit.LastMember(members, "model")
		switch {
		case model == "" && !found:
			return nil
		case model == "":
			out, err = jsonedit.RemoveMember(src, root, i)
		case found:
			value, _ := json.Marshal(model)
			if string(src[members[i].Val.Start:members[i].Val.End]) == string(value) {
				return nil
			}
			out = append(append(append([]byte{}, src[:members[i].Val.Start]...), value...), src[members[i].Val.End:]...)
		default:
			out, err = jsonedit.AddMember(src, root, "model", model, jsonedit.DetectStyle(src))
		}
		if err != nil {
			return err
		}
	}
	mode := os.FileMode(0o600)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
		if _, err := backup.NewOperations(home).Create([]string{path}, "Before changing Claude's default model from the Active Stack panel"); err != nil {
			return err
		}
	} else if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	_, err = filemerge.WriteFileAtomicPreservingParent(path, out, mode)
	return err
}
