package providers

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	maxProjectDocumentSize = 1 << 20
	maxProjectDocuments    = 500
	maxDocumentVisits      = 5000
	maxDocumentDepth       = 8
)

var documentFolders = []string{"docs", "knowledge-base", "openspec", "design-system"}
var rootDocuments = []string{
	"AGENTS", "ARCHITECTURE", "CHANGES", "CLAUDE", "CODE_OF_CONDUCT", "CONTRIBUTING",
	"DESIGN", "GEMINI", "MANUAL-METODOLOGICO", "PROPOSAL", "README", "ROADMAP", "SECURITY", "SPEC", "TASKS", "TODO",
}

type ProjectDocumentEntry struct {
	Path string `json:"path"`
}

type ProjectDocumentList struct {
	Files     []ProjectDocumentEntry `json:"files"`
	Truncated bool                   `json:"truncated"`
}

type ProjectDocument struct {
	Path     string `json:"path"`
	Markdown string `json:"markdown"`
}

func documentPath(name string) bool {
	if !fs.ValidPath(name) || !filepath.IsLocal(filepath.FromSlash(name)) || strings.ContainsRune(name, '\\') {
		return false
	}
	parts := strings.Split(name, "/")
	if len(parts) > maxDocumentDepth || slices.ContainsFunc(parts, func(part string) bool {
		return strings.HasPrefix(part, ".")
	}) {
		return false
	}
	ext := strings.ToLower(path.Ext(name))
	if ext != ".md" && ext != ".markdown" {
		return false
	}
	if len(parts) == 1 {
		base := strings.TrimSuffix(name, path.Ext(name))
		return slices.Contains(rootDocuments, strings.ToUpper(base))
	}
	return slices.Contains(documentFolders, parts[0])
}

func (r *ProjectRegistry) ProjectDocuments(project string) (ProjectDocumentList, error) {
	list := ProjectDocumentList{Files: []ProjectDocumentEntry{}}
	root, err := r.OpenProject(project)
	if err != nil {
		return list, errors.Join(ErrProjectUnavailable, err)
	}
	defer root.Close()

	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return list, err
	}
	add := func(name string, entry fs.DirEntry) {
		if !entry.Type().IsRegular() || !documentPath(name) {
			return
		}
		info, err := entry.Info()
		if err == nil && info.Size() <= maxProjectDocumentSize {
			list.Files = append(list.Files, ProjectDocumentEntry{Path: name})
		}
	}
	for _, entry := range entries {
		add(entry.Name(), entry)
	}
	visited := 0
	for _, folder := range documentFolders {
		info, err := root.Lstat(folder)
		if errors.Is(err, os.ErrNotExist) || (err == nil && !info.IsDir()) {
			continue
		}
		if err != nil {
			return list, err
		}
		err = fs.WalkDir(root.FS(), folder, func(name string, entry fs.DirEntry, walkErr error) error {
			visited++
			if visited > maxDocumentVisits || len(list.Files) >= maxProjectDocuments {
				list.Truncated = true
				return fs.SkipAll
			}
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() && (strings.HasPrefix(path.Base(name), ".") || strings.Count(name, "/")+1 >= maxDocumentDepth) {
				return fs.SkipDir
			}
			add(name, entry)
			return nil
		})
		if err != nil {
			return list, err
		}
		if list.Truncated {
			break
		}
	}
	slices.SortFunc(list.Files, func(a, b ProjectDocumentEntry) int { return strings.Compare(a.Path, b.Path) })
	return list, nil
}

func (r *ProjectRegistry) ProjectDocument(project, name string) (ProjectDocument, error) {
	if !documentPath(name) {
		return ProjectDocument{}, ErrProjectInput
	}
	root, err := r.OpenProject(project)
	if err != nil {
		return ProjectDocument{}, errors.Join(ErrProjectUnavailable, err)
	}
	defer root.Close()

	local := filepath.FromSlash(name)
	for parent := filepath.Dir(local); parent != "."; parent = filepath.Dir(parent) {
		info, err := root.Lstat(parent)
		if err != nil || !info.IsDir() {
			return ProjectDocument{}, ErrProjectUnavailable
		}
	}
	info, err := root.Lstat(local)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxProjectDocumentSize {
		return ProjectDocument{}, ErrProjectUnavailable
	}
	file, err := root.Open(local)
	if err != nil {
		return ProjectDocument{}, ErrProjectUnavailable
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return ProjectDocument{}, ErrProjectUnavailable
	}
	raw, err := io.ReadAll(io.LimitReader(file, maxProjectDocumentSize+1))
	if err != nil || len(raw) > maxProjectDocumentSize || !utf8.Valid(raw) {
		return ProjectDocument{}, ErrProjectUnavailable
	}
	return ProjectDocument{Path: name, Markdown: string(raw)}, nil
}

// ServeProjectDocuments is installed behind the GUI server's normal protected API.
func (r *ProjectRegistry) ServeProjectDocuments(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	project := req.PathValue("id")
	if name := req.URL.Query().Get("path"); name != "" {
		doc, err := r.ProjectDocument(project, name)
		writeProjectReply(w, http.StatusOK, doc, err)
		return
	}
	list, err := r.ProjectDocuments(project)
	writeProjectReply(w, http.StatusOK, list, err)
}
