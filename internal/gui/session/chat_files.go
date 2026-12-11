package session

import (
	"context"
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxFileMatches   = 50
	maxFileQueryLen  = 200
	maxFilesScanned  = 20000
	maxFileNameBytes = 300
)

// sensitiveFile mirrors SENSIBLE in web/src/agents/adjuntos.ts: names that hold
// credentials never show up in the "@" picker.
var sensitiveFile = regexp.MustCompile(`(?i)(^|/)(\.env(\..*)?|id_(rsa|dsa|ecdsa|ed25519)|.*\.(pem|key|p12|pfx|keystore|jks)|\.npmrc|\.netrc|credentials(\.json)?|secrets?(\.\w+)?)$`)

// skippedDirs are never listed or walked, whatever .gitignore says.
var skippedDirs = map[string]bool{".git": true, "node_modules": true}

// fileEntry is one row of the "@" menu: a file, or a folder when Dir is set.
type fileEntry struct {
	Path string `json:"path"`
	Dir  bool   `json:"dir,omitempty"`
}

type chatFiles struct {
	Files     []fileEntry `json:"files"`
	Truncated bool        `json:"truncated,omitempty"`
}

// serveFiles answers GET /api/v1/chat/files?projectId=&id=&q=. The router has
// already authenticated the request and checked Origin and Host. The folder is
// the chat's own; the query is only ever compared with names, never opened.
func (m *Manager) serveFiles(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	query := q.Get("q")
	if len(query) > maxFileQueryLen || !utf8.ValidString(query) || strings.ContainsRune(query, 0) {
		writeReply(w, nil, ErrInvalid)
		return
	}
	c, err := m.getChat(q.Get("projectId"), q.Get("id"))
	if err != nil {
		writeReply(w, nil, err)
		return
	}
	writeReply(w, c.files(r.Context(), query), nil)
}

// files lists up to maxFileMatches entries of one project folder level. It only
// reads names: no file content is opened.
func (c *chat) files(ctx context.Context, query string) chatFiles {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return listProjectFiles(ctx, c.directory, query)
}

// listProjectFiles browses one level, strictly inward: the query "src/ag" means
// "entries of src/ whose name contains ag". Folders come first. It never returns
// an absolute path, a ".." path, a symlink, or anything outside dir: every
// candidate is checked through os.Root.
func listProjectFiles(ctx context.Context, dir, query string) chatFiles {
	result := chatFiles{Files: []fileEntry{}}
	needle := strings.ToLower(strings.ReplaceAll(query, "\\", "/"))
	needle = strings.TrimPrefix(needle, "./")
	parent, prefix := "", needle
	if i := strings.LastIndex(needle, "/"); i >= 0 {
		parent, prefix = needle[:i], needle[i+1:]
	}
	if parent != "" && !acceptableFileName(parent) {
		return result
	}
	if strings.HasPrefix(needle, "/") || strings.Contains(prefix, ":") {
		return result
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return result
	}
	defer root.Close()

	candidates, ok := gitCandidates(ctx, dir)
	if !ok {
		candidates = walkCandidates(ctx, root)
	}
	base := ""
	if parent != "" {
		base = parent + "/"
	}

	type hit struct {
		entry fileEntry
		score int
	}
	seen := map[string]bool{}
	var hits []hit
	for _, name := range candidates {
		if ctx.Err() != nil {
			break
		}
		if !strings.HasPrefix(strings.ToLower(name), base) || !acceptableFileName(name) {
			continue
		}
		// Keep the real spelling of the parent: only the comparison is case-insensitive.
		rest := name[len(base):]
		isDir := false
		if i := strings.Index(rest, "/"); i >= 0 {
			rest, isDir = rest[:i], true
		}
		lower := strings.ToLower(rest)
		score := 0
		switch {
		case prefix == "" || strings.HasPrefix(lower, prefix):
		case strings.Contains(lower, prefix):
			score = 1
		default:
			continue
		}
		full := name[:len(base)] + rest
		if seen[full] || !acceptableFileName(full) {
			continue
		}
		seen[full] = true
		hits = append(hits, hit{fileEntry{full, isDir}, score})
	}
	sort.Slice(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.entry.Dir != b.entry.Dir {
			return a.entry.Dir
		}
		if a.score != b.score {
			return a.score < b.score
		}
		return a.entry.Path < b.entry.Path
	})
	// Only the best matches are checked on disk, so a huge tree costs 50 stats.
	for _, h := range hits {
		if len(result.Files) >= maxFileMatches {
			result.Truncated = true
			break
		}
		info, err := root.Lstat(h.entry.Path)
		if err != nil || (h.entry.Dir && !info.IsDir()) || (!h.entry.Dir && !info.Mode().IsRegular()) {
			continue
		}
		result.Files = append(result.Files, h.entry)
	}
	return result
}

// acceptableFileName keeps relative, clean, forward-slash paths that are not in
// a skipped folder and are not credential files.
func acceptableFileName(name string) bool {
	if name == "" || len(name) > maxFileNameBytes || !utf8.ValidString(name) ||
		strings.ContainsAny(name, "\x00\\\"\n\r") || strings.HasPrefix(name, "/") || !fs.ValidPath(name) || name == "." {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == ".." || skippedDirs[part] || strings.Contains(part, ":") {
			return false
		}
	}
	return !sensitiveFile.MatchString(name)
}

// gitCandidates lists tracked and untracked-but-not-ignored files, so .gitignore
// is respected. ok is false when dir is not a git work tree.
func gitCandidates(ctx context.Context, dir string) ([]string, bool) {
	output, err := workspaceGit(ctx, dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return nil, false
	}
	var out []string
	for _, name := range strings.Split(output, "\x00") {
		if name != "" {
			out = append(out, name)
		}
	}
	return out, true
}

// walkCandidates is the fallback outside git. It walks through os.Root, which
// refuses to follow a link out of the folder, and skips links altogether.
func walkCandidates(ctx context.Context, root *os.Root) []string {
	var out []string
	scanned := 0
	_ = fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || ctx.Err() != nil {
			return fs.SkipDir
		}
		if scanned++; scanned > maxFilesScanned {
			return fs.SkipAll
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			if skippedDirs[d.Name()] {
				return fs.SkipDir
			}
			return nil
		}
		out = append(out, p)
		return nil
	})
	return out
}
