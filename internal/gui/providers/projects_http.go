package providers

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const projectRequestLimit = 16 << 10

type ProjectDirectory struct {
	Path     string   `json:"path"`
	Display  string   `json:"display"`
	Children []string `json:"children"`
}

// directorySelection resolves the chooser's home-relative path. Only visible
// real directories enter the chooser, and the root handle confines lookups.
func (r *ProjectRegistry) directorySelection(selection string) (string, *os.Root, error) {
	if !filepath.IsAbs(r.home) {
		return "", nil, ErrProjectUnavailable
	}
	if selection == "" {
		selection = "."
	}
	if !fs.ValidPath(selection) || strings.ContainsRune(selection, '\\') {
		return "", nil, ErrProjectInput
	}
	if selection != "." {
		for _, segment := range strings.Split(selection, "/") {
			if !validProjectName(segment) {
				return "", nil, ErrProjectInput
			}
		}
	}
	home, err := filepath.EvalSymlinks(r.home)
	if err != nil {
		return "", nil, ErrProjectUnavailable
	}
	root, err := os.OpenRoot(home)
	if err != nil {
		return "", nil, ErrProjectUnavailable
	}
	defer root.Close()
	relative := filepath.FromSlash(selection)
	for dir := relative; dir != "."; dir = filepath.Dir(dir) {
		info, err := root.Lstat(dir)
		if err != nil || !info.IsDir() {
			return "", nil, ErrProjectUnavailable
		}
	}
	selected, err := root.OpenRoot(relative)
	if err != nil {
		return "", nil, ErrProjectUnavailable
	}
	return filepath.Join(home, relative), selected, nil
}

func (r *ProjectRegistry) directory(selection string) (ProjectDirectory, error) {
	display, root, err := r.directorySelection(selection)
	if err != nil {
		return ProjectDirectory{}, err
	}
	defer root.Close()
	children, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return ProjectDirectory{}, err
	}
	out := ProjectDirectory{Path: selection, Display: display, Children: []string{}}
	for _, child := range children {
		if child.IsDir() && validProjectName(child.Name()) {
			out.Children = append(out.Children, child.Name())
		}
	}
	slices.Sort(out.Children)
	return out, nil
}

func (r *ProjectRegistry) inspect(selection string) (ProjectInspection, error) {
	_, root, err := r.directorySelection(selection)
	if err != nil {
		return ProjectInspection{}, err
	}
	defer root.Close()
	return inspectProjectRoot(root), nil
}

func inspectProjectRoot(root *os.Root) ProjectInspection {
	git, gitErr := root.Lstat(".git")
	hasGit := gitErr == nil && (git.IsDir() || git.Mode().IsRegular())
	gitInfo := projectGit(root)
	openSpecStatus := projectMarkerStatus(root, "openspec", true)
	foundationMarker := projectMarkerStatus(root, ".active-orchestrator-state.json", false)
	foundationStatus := foundationMarker
	if foundationMarker == "present" && projectFoundation(root).Status != "available" {
		foundationStatus = "unreadable"
	}
	return ProjectInspection{
		Git: hasGit, GitInfo: gitInfo, OpenSpec: openSpecStatus == "present", Foundation: foundationMarker == "present",
		Checks: []ProjectCheck{
			{ID: "git", Source: ".git", Status: gitInfo.Status},
			{ID: "foundation", Source: ".active-orchestrator-state.json", Status: foundationStatus},
			{ID: "roadmap", Source: "CHANGES.md", Status: projectMarkerStatus(root, "CHANGES.md", false)},
			{ID: "design", Source: "design-system/README.md", Status: projectMarkerStatus(root, "design-system/README.md", false)},
			{ID: "openSpec", Source: "openspec/", Status: openSpecStatus},
			inspectAgentRules(root),
		},
	}
}

func inspectAgentRules(root *os.Root) ProjectCheck {
	names := []string{"AGENTS.md", "CLAUDE.md", "GEMINI.md"}
	check := ProjectCheck{ID: "agentRules", Source: strings.Join(names, " · "), Status: "missing"}
	for _, name := range names {
		switch projectMarkerStatus(root, name, false) {
		case "present":
			check.Source, check.Status = name, "present"
			return check
		case "unreadable":
			check.Source, check.Status = name, "unreadable"
		}
	}
	return check
}

// ServeProjects is the handler for the authenticated project collection.
// The server must wrap it in its session and provenance checks.
func (r *ProjectRegistry) ServeProjects(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodGet:
		list, err := r.List()
		writeProjectReply(w, http.StatusOK, list, err)
	case http.MethodPost:
		var input ProjectRequest
		if err := readProjectInput(w, req, &input); err != nil {
			writeProjectReply(w, http.StatusOK, nil, ErrProjectInput)
			return
		}
		dir, root, err := r.projectFolderForRegistration(req, input)
		if err != nil {
			writeProjectReply(w, http.StatusOK, nil, err)
			return
		}
		defer root.Close()
		project, err := r.addInFolder(req.Context(), input, dir, root)
		writeProjectReply(w, http.StatusCreated, project, err)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func readProjectInput(w http.ResponseWriter, req *http.Request, input any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, req.Body, projectRequestLimit))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil || decoder.Decode(new(any)) != io.EOF {
		return ErrProjectInput
	}
	return nil
}

func (r *ProjectRegistry) projectFolderForRegistration(req *http.Request, input ProjectRequest) (string, *os.Root, error) {
	if input.Selection == "" {
		return r.directorySelection(input.Path)
	}
	if input.Path != "" || !input.Confirmed {
		return "", nil, ErrProjectInput
	}
	return r.useNativeDirectory(input.Selection, req.Header.Get(nativeSessionHeader), input.Action, true)
}

func (r *ProjectRegistry) ServeProjectDirectories(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	folders, err := r.directory(req.URL.Query().Get("path"))
	writeProjectReply(w, http.StatusOK, folders, err)
}

func (r *ProjectRegistry) ServeProjectInspection(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodGet:
		inspection, err := r.inspect(req.URL.Query().Get("path"))
		writeProjectReply(w, http.StatusOK, inspection, err)
	case http.MethodPost:
		w.Header().Set("Cache-Control", "no-store")
		var input struct {
			Selection string `json:"selection"`
		}
		if err := readProjectInput(w, req, &input); err != nil || input.Selection == "" {
			writeProjectReply(w, http.StatusOK, nil, ErrProjectInput)
			return
		}
		_, root, err := r.useNativeDirectory(input.Selection, req.Header.Get(nativeSessionHeader), "open", false)
		if err != nil {
			writeProjectReply(w, http.StatusOK, nil, err)
			return
		}
		defer root.Close()
		writeProjectReply(w, http.StatusOK, inspectProjectRoot(root), nil)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// ServeRegisteredProject resolves an ID through the same folder checks used by
// project operations before publishing the registered name and path.
func (r *ProjectRegistry) ServeRegisteredProject(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	id := req.PathValue("id")
	root, err := r.OpenProject(id)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			err = ErrProjectUnavailable
		}
		writeProjectReply(w, http.StatusOK, nil, err)
		return
	}
	defer root.Close()
	folder := root.Name()
	writeProjectReply(w, http.StatusOK, Project{ID: id, Name: filepath.Base(folder), Path: folder}, nil)
}

// ServeProjectRemove unregisters a project (POST, not DELETE, like the rest of
// the panel's writes). Only the registry record is removed.
func (r *ProjectRegistry) ServeProjectRemove(w http.ResponseWriter, req *http.Request) {
	if err := r.Remove(req.PathValue("id")); err != nil {
		writeProjectReply(w, http.StatusOK, nil, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeProjectReply(w http.ResponseWriter, status int, payload any, err error) {
	if err != nil {
		var code string
		switch {
		case errors.Is(err, ErrProjectInput):
			status, code = http.StatusBadRequest, "invalid"
		case errors.Is(err, ErrProjectUnavailable):
			status, code = http.StatusNotFound, "unavailable"
		case errors.Is(err, ErrProjectBlocked):
			status, code = http.StatusConflict, "blocked"
		case errors.Is(err, ErrProjectExists):
			status, code = http.StatusConflict, "exists"
		case errors.Is(err, ErrProjectGit):
			status, code = http.StatusBadGateway, "git"
		case errors.Is(err, errNativePickerUnavailable):
			status, code = http.StatusServiceUnavailable, "native_picker_unavailable"
		case errors.Is(err, errNativePickerBusy):
			status, code = http.StatusConflict, "native_picker_busy"
		case errors.Is(err, errNativeWriteUnavailable):
			status, code = http.StatusUnprocessableEntity, "native_write_unavailable"
		case errors.Is(err, errNativeSelectionExpired):
			status, code = http.StatusGone, "native_selection_expired"
		default:
			status, code = http.StatusInternalServerError, "registry"
		}
		payload = map[string]string{"error": code}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
