package codex

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const maxPreview = 32 << 10

type fileChange struct {
	Path string
	Diff string
	Kind struct {
		Type string
		Move *string `json:"move_path"`
	}
}

// relativeChangePath returns the path of a change inside directory, with slashes.
func relativeChangePath(directory, path string) (string, bool) {
	if filepath.IsAbs(path) {
		relative, err := filepath.Rel(directory, path)
		if err != nil {
			return "", false
		}
		path = relative
	}
	return filepath.ToSlash(path), filepath.IsLocal(path)
}

func reviewableChange(directory string, change fileChange, id string) (drivers.Approval, bool) {
	var out drivers.Approval
	if !validText(change.Diff) || len(change.Diff) > maxPreview || change.Kind.Move != nil {
		return out, false
	}
	wirePath, ok := relativeChangePath(directory, change.Path)
	if !ok || !fs.ValidPath(wirePath) || wirePath == "." || len(wirePath) > 1024 || strings.ContainsAny(wirePath, "\\:") {
		return out, false
	}
	path, err := filepath.Localize(wirePath)
	if err != nil {
		return out, false
	}
	for _, segment := range strings.Split(strings.ToLower(wirePath), "/") {
		switch segment {
		case ".git", ".ssh", ".gnupg", ".codex", ".claude", ".opencode", ".env", ".netrc", ".npmrc", ".pypirc":
			return out, false
		}
		if strings.HasPrefix(segment, ".env.") {
			return out, false
		}
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return out, false
	}
	defer root.Close()
	for dir := filepath.Dir(path); dir != "."; dir = filepath.Dir(dir) {
		info, err := root.Lstat(dir)
		if err != nil || !info.IsDir() {
			return out, false
		}
	}
	out = drivers.Approval{ID: id, Path: wirePath, Tool: "apply_patch"}
	info, err := root.Lstat(path)
	switch change.Kind.Type {
	case "add":
		out.Operation, out.After = drivers.CreateFile, change.Diff
		return out, errors.Is(err, fs.ErrNotExist)
	case "update":
		if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
			return drivers.Approval{}, false
		}
		file, err := root.Open(path)
		if err != nil {
			return drivers.Approval{}, false
		}
		defer file.Close()
		opened, err := file.Stat()
		if err != nil || !os.SameFile(info, opened) {
			return drivers.Approval{}, false
		}
		content, err := io.ReadAll(io.LimitReader(file, (1<<20)+1))
		if err != nil || len(content) > 1<<20 || !validText(string(content)) {
			return drivers.Approval{}, false
		}
		out.Operation = drivers.EditFile
		out.Before, out.After = oneHunk(change.Diff, content)
		out.LineEndings = mixesLineEndings(out.Before, out.After)
		return out, out.Before != ""
	}
	return drivers.Approval{}, false
}

// validText accepts Windows line endings. A carriage return anywhere else is
// refused: it can hide text from the person who reviews the change.
func validText(value string) bool {
	return utf8.ValidString(value) && !strings.Contains(value, "\x00") &&
		strings.Count(value, "\r") == strings.Count(value, "\r\n")
}

// mixesLineEndings reports whether the reviewed text, before or after the change,
// has both kinds of line ending. The preview cannot tell them apart, so the person
// is warned even when the change keeps them.
func mixesLineEndings(before, after string) bool {
	windows := strings.Count(before, "\r\n") + strings.Count(after, "\r\n")
	return windows > 0 && windows < strings.Count(before, "\n")+strings.Count(after, "\n")
}

var header = regexp.MustCompile(`^@@ -([0-9]+)(?:,([0-9]+))? \+([0-9]+)(?:,([0-9]+))? @@$`)

// oneHunk verifies the actual text and absolute line offset in the only
// supported update format. It refuses a second hunk and duplicate preimages.
func oneHunk(diff string, file []byte) (string, string) {
	head, body, ok := strings.Cut(diff, "\n")
	ranges := header.FindStringSubmatch(head)
	if !ok || ranges == nil || !strings.HasSuffix(body, "\n") {
		return "", ""
	}
	oldStart, _ := strconv.Atoi(ranges[1])
	newStart, _ := strconv.Atoi(ranges[3])
	if oldStart < 1 || newStart != oldStart {
		return "", ""
	}
	oldCount, newCount := 1, 1
	if ranges[2] != "" {
		oldCount, _ = strconv.Atoi(ranges[2])
	}
	if ranges[4] != "" {
		newCount, _ = strconv.Atoi(ranges[4])
	}
	var before, after strings.Builder
	var actualOld, actualNew int
	for _, line := range strings.Split(strings.TrimSuffix(body, "\n"), "\n") {
		if line == "" {
			return "", ""
		}
		switch line[0] {
		case ' ':
			before.WriteString(line[1:] + "\n")
			after.WriteString(line[1:] + "\n")
			actualOld++
			actualNew++
		case '-':
			before.WriteString(line[1:] + "\n")
			actualOld++
		case '+':
			after.WriteString(line[1:] + "\n")
			actualNew++
		default:
			return "", ""
		}
	}
	if actualOld != oldCount || actualNew != newCount || actualOld == 0 ||
		before.String() == after.String() || before.Len()+after.Len() > maxPreview {
		return "", ""
	}
	index := 0
	for line := 1; line < oldStart; line++ {
		next := bytes.IndexByte(file[index:], '\n')
		if next < 0 {
			return "", ""
		}
		index += next + 1
	}
	preimage := []byte(before.String())
	if !bytes.HasPrefix(file[index:], preimage) || bytes.Count(file, preimage) != 1 {
		return "", ""
	}
	return before.String(), after.String()
}
