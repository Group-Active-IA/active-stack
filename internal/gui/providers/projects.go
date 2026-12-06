package providers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/filemerge"
)

var (
	ErrProjectInput       = errors.New("invalid project selection")
	ErrProjectExists      = errors.New("project destination already exists")
	ErrProjectGit         = errors.New("git project operation failed")
	ErrProjectUnavailable = errors.New("project folder is unavailable")
)

type Project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

type ProjectRequest struct {
	Action    string `json:"action"`
	Path      string `json:"path"`
	Selection string `json:"selection,omitempty"`
	URL       string `json:"url,omitempty"`
	Name      string `json:"name,omitempty"`
	Confirmed bool   `json:"confirmed,omitempty"`
}

type ProjectInspection struct {
	Git        bool           `json:"git"`
	OpenSpec   bool           `json:"openSpec"`
	Foundation bool           `json:"foundation"`
	GitInfo    ProjectGit     `json:"gitInfo"`
	Checks     []ProjectCheck `json:"checks"`
}

type ProjectCheck struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Status string `json:"status"`
}

type ProjectRegistry struct {
	home              string
	runGit            func(context.Context, string, ...string) error
	dashboardSessions dashboardSessions
	pickNative        func(context.Context) (string, error)
	nativeMu          sync.Mutex
	cancelNative      context.CancelFunc
	nativeDisabled    bool
	nativeGrants      map[string]*nativeDirectoryGrant
}

func NewProjectRegistry(home string) *ProjectRegistry {
	return &ProjectRegistry{home: home, runGit: runProjectGit, pickNative: pickNativeDirectory}
}

func (r *ProjectRegistry) store() (string, error) {
	if !filepath.IsAbs(r.home) {
		return "", ErrProjectUnavailable
	}
	home, err := filepath.EvalSymlinks(r.home)
	if err != nil {
		return "", err
	}
	dir := home
	for _, part := range []string{".active-stack", "gui", "projects"} {
		dir = filepath.Join(dir, part)
		info, err := os.Lstat(dir)
		if err == nil && !info.IsDir() {
			return "", ErrProjectUnavailable
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	return dir, nil
}

func projectID(dir string) string {
	sum := sha256.Sum256([]byte(dir))
	return hex.EncodeToString(sum[:16])
}

func (r *ProjectRegistry) List() ([]Project, error) {
	store, err := r.store()
	if err != nil {
		return nil, err
	}
	list := []Project{}
	entries, err := os.ReadDir(store)
	if errors.Is(err, os.ErrNotExist) {
		return list, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".json")
		if ok && validProjectID(id) {
			project, err := loadProject(store, id)
			if err != nil {
				return nil, err
			}
			list = append(list, project)
		}
	}
	slices.SortFunc(list, func(a, b Project) int { return strings.Compare(a.Path, b.Path) })
	return list, nil
}

func validProjectID(id string) bool {
	decoded, err := hex.DecodeString(id)
	return err == nil && len(decoded) == 16 && strings.ToLower(id) == id
}

func loadProject(store, id string) (Project, error) {
	if !validProjectID(id) {
		return Project{}, ErrProjectInput
	}
	file := filepath.Join(store, id+".json")
	info, err := os.Lstat(file)
	if err != nil {
		return Project{}, err
	}
	if !info.Mode().IsRegular() {
		return Project{}, ErrProjectUnavailable
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return Project{}, err
	}
	var project Project
	if err := json.Unmarshal(data, &project); err != nil {
		return Project{}, err
	}
	if project.ID != id || !filepath.IsAbs(project.Path) || projectID(project.Path) != id ||
		filepath.Base(project.Path) != project.Name {
		return Project{}, ErrProjectUnavailable
	}
	return project, nil
}

// Remove unregisters a project. It deletes only the registry record in the
// profile; the project folder and its files are never touched.
func (r *ProjectRegistry) Remove(id string) error {
	if !validProjectID(id) {
		return ErrProjectInput
	}
	store, err := r.store()
	if err != nil {
		return ErrProjectUnavailable
	}
	file := filepath.Join(store, id+".json")
	info, err := os.Lstat(file)
	if errors.Is(err, os.ErrNotExist) {
		return ErrProjectUnavailable
	}
	if err != nil || !info.Mode().IsRegular() {
		return ErrProjectUnavailable
	}
	if err := os.Remove(file); err != nil {
		return ErrProjectUnavailable
	}
	return nil
}

// OpenProject returns a filesystem root that prevents reads from escaping the
// registered directory. A replaced folder symlink does not grant a new root.
func (r *ProjectRegistry) OpenProject(id string) (*os.Root, error) {
	store, err := r.store()
	if err != nil {
		return nil, err
	}
	project, err := loadProject(store, id)
	if err != nil {
		return nil, err
	}
	folder, err := filepath.EvalSymlinks(project.Path)
	if err != nil || folder != project.Path {
		return nil, ErrProjectUnavailable
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	actual, resolveErr := filepath.EvalSymlinks(folder)
	openedInfo, openedErr := root.Stat(".")
	pathInfo, pathErr := os.Lstat(folder)
	if resolveErr != nil || actual != folder || openedErr != nil || pathErr != nil || !os.SameFile(openedInfo, pathInfo) {
		root.Close()
		return nil, ErrProjectUnavailable
	}
	return root, nil
}

// ReadFile is for project providers. The HTTP registry API exposes no general
// file reads; document providers must further limit what they publish.
func (r *ProjectRegistry) ReadFile(id, name string, limit int64) ([]byte, error) {
	if !filepath.IsLocal(name) || name == "." || limit <= 0 || limit > 16<<20 {
		return nil, ErrProjectInput
	}
	root, err := r.OpenProject(id)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	info, err := root.Stat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, ErrProjectInput
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, ErrProjectUnavailable
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, ErrProjectInput
	}
	return data, nil
}

func (r *ProjectRegistry) Add(ctx context.Context, req ProjectRequest) (Project, error) {
	if req.Selection != "" || !filepath.IsAbs(req.Path) {
		return Project{}, ErrProjectInput
	}
	folder, err := filepath.EvalSymlinks(req.Path)
	if err != nil {
		return Project{}, ErrProjectUnavailable
	}
	parent, err := os.OpenRoot(folder)
	if err != nil {
		return Project{}, ErrProjectUnavailable
	}
	defer parent.Close()
	return r.addInFolder(ctx, req, folder, parent)
}

func (r *ProjectRegistry) addInFolder(ctx context.Context, req ProjectRequest, folder string, parent *os.Root) (Project, error) {
	canonical, err := filepath.EvalSymlinks(folder)
	info, statErr := parent.Stat(".")
	current, pathErr := os.Stat(folder)
	if err != nil || canonical != folder || statErr != nil || pathErr != nil || !os.SameFile(info, current) {
		return Project{}, ErrProjectUnavailable
	}
	switch req.Action {
	case "open":
		return r.register(folder)
	case "create", "clone":
		if !req.Confirmed {
			return Project{}, ErrProjectInput
		}
	default:
		return Project{}, ErrProjectInput
	}
	anchorWrite, err := r.requiresNativeAnchor(folder, req)
	if err != nil {
		return Project{}, err
	}

	name := req.Name
	args := []string{"init", "--template=", "."}
	if req.Action == "clone" {
		remote, fallback, err := validateCloneURL(req.URL)
		if err != nil {
			return Project{}, err
		}
		args = []string{"clone", "--template=", "--no-recurse-submodules", "--", remote, "."}
		if name == "" {
			name = fallback
		}
	}
	if !validProjectName(name) {
		return Project{}, ErrProjectInput
	}
	if err := parent.Mkdir(name, 0o755); errors.Is(err, os.ErrExist) {
		return Project{}, ErrProjectExists
	} else if err != nil {
		return Project{}, err
	}
	dest := filepath.Join(folder, name)
	reserved, err := parent.Lstat(name)
	if err != nil || !reserved.IsDir() {
		return Project{}, ErrProjectUnavailable
	}
	cleanup := func(failure error) (Project, error) {
		current, err := parent.Lstat(name)
		if err == nil && os.SameFile(reserved, current) {
			// Only remove an empty reservation. Once files exist, their
			// ownership cannot be inferred from the directory identity.
			return Project{}, errors.Join(failure, parent.Remove(name))
		}
		return Project{}, failure
	}
	canonical, err = filepath.EvalSymlinks(dest)
	current, pathErr = os.Stat(dest)
	if err != nil || canonical != dest || pathErr != nil || !os.SameFile(reserved, current) {
		return cleanup(ErrProjectUnavailable)
	}
	gitDir := dest
	releaseAnchor := func() {}
	if anchorWrite {
		anchored, release, err := anchorNativeGit(parent, name, reserved)
		if err != nil {
			return cleanup(err)
		}
		releaseAnchor = sync.OnceFunc(release)
		defer releaseAnchor()
		gitDir = anchored
	}
	if err := r.runGit(ctx, gitDir, args...); err != nil {
		releaseAnchor()
		return cleanup(errors.Join(ErrProjectGit, err))
	}
	if err := ctx.Err(); err != nil {
		releaseAnchor()
		return cleanup(err)
	}
	current, pathErr = os.Lstat(dest)
	if pathErr != nil || !os.SameFile(reserved, current) {
		return cleanup(ErrProjectUnavailable)
	}
	if anchorWrite {
		actual, err := filepath.EvalSymlinks(dest)
		actualInfo, infoErr := reopenedDirectoryIdentity(dest)
		if err != nil || actual != dest || infoErr != nil || !os.SameFile(reserved, actualInfo) {
			releaseAnchor()
			return cleanup(ErrProjectUnavailable)
		}
	}
	p, err := r.register(dest)
	if err != nil {
		releaseAnchor()
		return cleanup(err)
	}
	return p, nil
}

func (r *ProjectRegistry) register(folder string) (Project, error) {
	store, err := r.store()
	if err != nil {
		return Project{}, err
	}
	if protectedProjectPath(folder, store) {
		return Project{}, ErrProjectInput
	}
	p := Project{ID: projectID(folder), Name: filepath.Base(folder), Path: folder}
	file := filepath.Join(store, p.ID+".json")
	if _, err := os.Lstat(file); err == nil {
		return loadProject(store, p.ID)
	} else if !errors.Is(err, os.ErrNotExist) {
		return Project{}, err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return Project{}, err
	}
	_, err = filemerge.WriteFileAtomicPreservingParent(file, data, 0o600)
	return p, err
}

// Distinct literal drive letters are not necessarily distinct volumes (SUBST).
// Folder selections use canonical paths, and the Windows platform check does
// not accept drive aliases. All other Rel errors are fail-closed.
func projectPathContains(parent, child string) bool {
	if distinctProjectVolumes(parent, child) {
		return false
	}
	relative, err := filepath.Rel(parent, child)
	return err != nil || filepath.IsLocal(relative)
}

func protectedProjectPath(folder, store string) bool {
	return projectPathContains(folder, store) || projectPathContains(filepath.Dir(store), folder)
}

func validProjectName(name string) bool {
	return name != "" && !strings.HasPrefix(name, ".") && strings.TrimSpace(name) == name &&
		!strings.HasSuffix(name, ".") && filepath.IsLocal(name) &&
		!strings.ContainsAny(name, "/\\:\x00<>|?*\"")
}

func validateCloneURL(raw string) (remote string, name string, err error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "ssh") || u.Hostname() == "" ||
		u.Opaque != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Path == "" {
		return "", "", ErrProjectInput
	}
	if u.User != nil {
		if _, hasPassword := u.User.Password(); u.Scheme != "ssh" || hasPassword || u.User.Username() == "" {
			return "", "", ErrProjectInput
		}
	}
	name = strings.TrimSuffix(path.Base(u.Path), ".git")
	if !validProjectName(name) {
		return "", "", ErrProjectInput
	}
	return u.String(), name, nil
}

func runProjectGit(ctx context.Context, dir string, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{
		"-c", "protocol.file.allow=never", "-c", "protocol.ext.allow=never", "-c", "credential.interactive=never",
	}, args...)...)
	cmd.Dir = dir
	// Do not inherit variables that redirect Git to a different repository,
	// worktree, config or writable index. Ordinary process credentials and
	// platform environment remain under Git's control.
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(strings.ToUpper(key), "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
	return cmd.Run()
}
