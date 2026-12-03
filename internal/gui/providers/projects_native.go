package providers

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

const (
	nativePickerTimeout = 90 * time.Second
	nativeGrantLifetime = 3 * time.Minute
	maxNativeGrants     = 16
	maxNativePath       = 16 << 10
	nativeSessionHeader = "X-Active-Stack-Session"
)

var (
	errNativePickerUnavailable = errors.New("native directory picker unavailable")
	errNativePickerBusy        = errors.New("native directory picker already active")
	errNativeWriteUnavailable  = errors.New("native directory cannot be anchored for writing")
	errNativeSelectionExpired  = errors.New("native directory selection expired or unavailable")
)

type nativeDirectoryReply struct {
	Path      string `json:"path,omitempty"`
	Selection string `json:"selection,omitempty"`
	Cancelled bool   `json:"cancelled,omitempty"`
}

type nativeDirectoryGrant struct {
	path, action string
	session      [sha256.Size]byte
	root         *os.Root
	identity     os.FileInfo
	expires      time.Time
	timer        *time.Timer
}

func localDriveLetter(name string) bool {
	return len(name) == 2 && name[1] == ':' && (name[0] >= 'A' && name[0] <= 'Z' || name[0] >= 'a' && name[0] <= 'z')
}

func validNativeAbsolute(path string) bool {
	return len(path) > 0 && len(path) <= maxNativePath && !strings.ContainsFunc(path, unicode.IsControl) &&
		filepath.IsAbs(path) && !strings.HasPrefix(path, `\\`) && !strings.HasPrefix(path, "//") &&
		(filepath.VolumeName(path) == "" || localDriveLetter(filepath.VolumeName(path)))
}

func (r *ProjectRegistry) validateNativeDirectory(path string, root *os.Root, identity os.FileInfo) error {
	store, err := r.store()
	if err != nil {
		return ErrProjectUnavailable
	}
	// In addition to the registry itself, do not expose the application data
	// tree via a directory selected from outside the home-relative chooser.
	appData := filepath.Dir(filepath.Dir(store))
	if filepath.Dir(path) == path || protectedProjectPath(path, store) || projectPathContains(appData, path) {
		return ErrProjectInput
	}
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil || canonical != path || !nativeLocalPath(path, root) {
		return ErrProjectUnavailable
	}
	current, err := reopenedDirectoryIdentity(path)
	if err != nil || !os.SameFile(identity, current) {
		return ErrProjectUnavailable
	}
	return nil
}

func reopenedDirectoryIdentity(path string) (os.FileInfo, error) {
	dir, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	info, err := dir.Stat()
	if err != nil || !info.IsDir() {
		return nil, ErrProjectUnavailable
	}
	return info, nil
}

func (r *ProjectRegistry) chooseNativeDirectory(ctx context.Context, action, session string) (nativeDirectoryReply, error) {
	if session == "" || action != "open" && action != "create" && action != "clone" {
		return nativeDirectoryReply{}, ErrProjectInput
	}
	ctx, cancel := context.WithTimeout(ctx, nativePickerTimeout)
	defer cancel()
	r.nativeMu.Lock()
	if r.nativeDisabled {
		r.nativeMu.Unlock()
		return nativeDirectoryReply{}, errNativePickerUnavailable
	}
	if r.cancelNative != nil || len(r.nativeGrants) >= maxNativeGrants {
		r.nativeMu.Unlock()
		return nativeDirectoryReply{}, errNativePickerBusy
	}
	r.cancelNative = cancel
	r.nativeMu.Unlock()
	defer func() {
		r.nativeMu.Lock()
		r.cancelNative = nil
		r.nativeMu.Unlock()
	}()

	raw, err := r.pickNative(ctx)
	if err != nil || ctx.Err() != nil {
		return nativeDirectoryReply{}, errNativePickerUnavailable
	}
	if raw == "" {
		return nativeDirectoryReply{Cancelled: true}, nil
	}
	if !validNativeAbsolute(raw) {
		return nativeDirectoryReply{}, ErrProjectInput
	}
	path, err := filepath.EvalSymlinks(raw)
	if err != nil || !validNativeAbsolute(path) {
		return nativeDirectoryReply{}, ErrProjectUnavailable
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nativeDirectoryReply{}, ErrProjectUnavailable
	}
	info, err := root.Stat(".")
	if err != nil {
		_ = root.Close()
		return nativeDirectoryReply{}, ErrProjectUnavailable
	}
	if err := r.validateNativeDirectory(path, root, info); err != nil {
		_ = root.Close()
		return nativeDirectoryReply{}, err
	}
	if _, err := r.requiresNativeAnchor(path, ProjectRequest{Action: action, Selection: "native"}); err != nil {
		_ = root.Close()
		return nativeDirectoryReply{}, err
	}
	token := rand.Text()
	grant := &nativeDirectoryGrant{path: path, action: action, session: sha256.Sum256([]byte(session)),
		root: root, identity: info, expires: time.Now().Add(nativeGrantLifetime)}
	r.nativeMu.Lock()
	defer r.nativeMu.Unlock()
	if ctx.Err() != nil {
		_ = root.Close()
		return nativeDirectoryReply{}, errNativePickerUnavailable
	}
	if r.nativeGrants == nil {
		r.nativeGrants = make(map[string]*nativeDirectoryGrant)
	}
	r.nativeGrants[token] = grant
	grant.timer = time.AfterFunc(nativeGrantLifetime, func() {
		r.nativeMu.Lock()
		defer r.nativeMu.Unlock()
		if current := r.nativeGrants[token]; current == grant {
			r.removeNativeGrant(token)
		}
	})
	return nativeDirectoryReply{Path: path, Selection: token}, nil
}

// removeNativeGrant needs nativeMu. The original directory handle keeps the
// selected file identity reserved until the grant ceases to exist.
func (r *ProjectRegistry) removeNativeGrant(token string) {
	if grant := r.nativeGrants[token]; grant != nil {
		delete(r.nativeGrants, token)
		grant.timer.Stop()
		_ = grant.root.Close()
	}
}

func (r *ProjectRegistry) useNativeDirectory(token, session, action string, consume bool) (string, *os.Root, error) {
	r.nativeMu.Lock()
	defer r.nativeMu.Unlock()
	grant := r.nativeGrants[token]
	if grant == nil || session == "" || grant.session != sha256.Sum256([]byte(session)) {
		return "", nil, errNativeSelectionExpired
	}
	if !time.Now().Before(grant.expires) {
		r.removeNativeGrant(token)
		return "", nil, errNativeSelectionExpired
	}
	if action != grant.action {
		return "", nil, ErrProjectInput
	}
	if consume {
		defer r.removeNativeGrant(token)
	}
	if err := r.validateNativeDirectory(grant.path, grant.root, grant.identity); err != nil {
		return "", nil, err
	}
	root, err := grant.root.OpenRoot(".")
	if err != nil {
		return "", nil, ErrProjectUnavailable
	}
	return grant.path, root, nil
}

func (r *ProjectRegistry) requiresNativeAnchor(folder string, req ProjectRequest) (bool, error) {
	if req.Selection == "" || req.Action == "open" {
		return false, nil
	}
	home, err := filepath.EvalSymlinks(r.home)
	if err != nil {
		return false, ErrProjectUnavailable
	}
	relative, err := filepath.Rel(home, folder)
	if err == nil && filepath.IsLocal(relative) {
		return false, nil
	}
	if (err != nil && !distinctProjectVolumes(home, folder)) || !canAnchorNativeGit(folder) {
		return false, errNativeWriteUnavailable
	}
	return true, nil
}

func (r *ProjectRegistry) ServeNativeDirectory(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Action string `json:"action"`
	}
	if err := readProjectInput(w, req, &input); err != nil {
		writeProjectReply(w, http.StatusOK, nil, err)
		return
	}
	reply, err := r.chooseNativeDirectory(req.Context(), input.Action, req.Header.Get(nativeSessionHeader))
	w.Header().Set("Cache-Control", "no-store")
	writeProjectReply(w, http.StatusOK, reply, err)
}

func (r *ProjectRegistry) ServeNativeDirectoryRevoke(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Selection string `json:"selection"`
	}
	if err := readProjectInput(w, req, &input); err != nil || input.Selection == "" {
		writeProjectReply(w, http.StatusOK, nil, ErrProjectInput)
		return
	}
	session := req.Header.Get(nativeSessionHeader)
	r.nativeMu.Lock()
	if grant := r.nativeGrants[input.Selection]; grant != nil && session != "" && grant.session == sha256.Sum256([]byte(session)) {
		r.removeNativeGrant(input.Selection)
	}
	r.nativeMu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

// ClearNativeDirectoryGrants invalidates all outstanding grants and stops any
// picker when the server session is revoked or the GUI stops.
func (r *ProjectRegistry) ClearNativeDirectoryGrants() {
	r.nativeMu.Lock()
	defer r.nativeMu.Unlock()
	r.nativeDisabled = true
	if r.cancelNative != nil {
		r.cancelNative()
	}
	for token := range r.nativeGrants {
		r.removeNativeGrant(token)
	}
}

// Do not embed bytes.Buffer: its promoted ReadFrom would let io.Copy bypass
// Write's limit when draining a native process pipe.
type nativePickerBuffer struct{ buffer bytes.Buffer }

func (b *nativePickerBuffer) Write(p []byte) (int, error) {
	if len(p) > maxNativePath-b.buffer.Len() {
		return 0, errNativePickerUnavailable
	}
	return b.buffer.Write(p)
}
