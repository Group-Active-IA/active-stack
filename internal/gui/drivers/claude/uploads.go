package claude

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func isDirectory(path string) bool {
	if path == "" || !filepath.IsAbs(path) {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// checkLocalFiles refuses an inline PDF, uploads when the chat has no readable upload folder,
// and any path that is not a file inside it (the server builds them, so this
// only guards against a wiring mistake).
func (s *conversation) checkLocalFiles(msg drivers.Message) error {
	for _, f := range msg.Attachments {
		if f.MediaType == drivers.MediaPDF {
			return drivers.ErrInvalid // a PDF goes by upload, never inside the message
		}
	}
	if len(msg.Files) == 0 {
		return nil
	}
	if s.filesDir == "" {
		return drivers.ErrUnsupported
	}
	for _, f := range msg.Files {
		if f.Path == "" || !within(s.filesDir, f.Path) || (f.TextPath != "" && !within(s.filesDir, f.TextPath)) ||
			strings.TrimSpace(f.Name) == "" {
			return drivers.ErrInvalid
		}
	}
	return nil
}

func within(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// withPathPrefix puts dir in front of the PATH of one process environment. The
// variable is called Path on Windows, so the name is matched without case.
func withPathPrefix(env []string, dir string) []string {
	out := make([]string, 0, len(env)+1)
	done := false
	for _, entry := range env {
		name, value, _ := strings.Cut(entry, "=")
		if !done && strings.EqualFold(name, "PATH") {
			if value != "" {
				value = string(os.PathListSeparator) + value
			}
			entry, done = name+"="+dir+value, true
		}
		out = append(out, entry)
	}
	if !done {
		out = append(out, "PATH="+dir)
	}
	return out
}

// denyBlocksFolder says whether one of the person's Read deny rules reaches a
// file inside the chat's upload folder. Uploads are then switched off instead of
// being offered and refused at the first read. The rules are matched like
// gitignore patterns, as Claude Code does; the match errs towards "blocked".
// [revisar] the matcher covers the usual forms (**, *, ?, ~/, //abs), not every
// gitignore corner.
func denyBlocksFolder(rules []string, dir string) bool {
	home, _ := os.UserHomeDir()
	posix := posixAbsolute(dir)
	samples := []string{"/" + posix + "/x.pdf", "/" + posix + "/x.txt"}
	for _, rule := range rules {
		if rule == "Read" {
			return true
		}
		pattern, ok := strings.CutPrefix(rule, "Read(")
		pattern, closed := strings.CutSuffix(pattern, ")")
		if !ok || !closed {
			return true // a rule that cannot be read is treated as blocking
		}
		re, err := denyPattern(pattern, home)
		if err != nil {
			return true
		}
		for _, sample := range samples {
			if re.MatchString(sample) {
				return true
			}
		}
	}
	return false
}

func denyPattern(pattern, home string) (*regexp.Regexp, error) {
	anchored := false
	switch {
	case strings.HasPrefix(pattern, "//"):
		pattern, anchored = pattern[1:], true // //c/Users/a -> /c/Users/a
	case strings.HasPrefix(pattern, "~/"):
		pattern, anchored = "/"+posixAbsolute(filepath.Join(home, pattern[2:])), true
	case strings.HasPrefix(pattern, "/"):
		anchored = true
	}
	var b strings.Builder
	b.WriteString("^")
	if !anchored {
		b.WriteString("(.*/)?")
	}
	for i := 0; i < len(pattern); i++ {
		switch c := pattern[i]; {
		case c == '*' && i+1 < len(pattern) && pattern[i+1] == '*':
			i++
			if i+1 < len(pattern) && pattern[i+1] == '/' {
				i++
				b.WriteString("(.*/)?")
			} else {
				b.WriteString(".*")
			}
		case c == '*':
			b.WriteString("[^/]*")
		case c == '?':
			b.WriteString("[^/]")
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	// A folder pattern covers what it holds.
	b.WriteString("(/.*)?$")
	return regexp.Compile("(?i)" + b.String())
}
