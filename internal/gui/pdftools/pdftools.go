// Package pdftools provides pdftoppm and pdfinfo (Poppler) for Claude Code's
// Read tool, which opens PDFs with more than 10 pages as page images. Poppler is
// downloaded once, with a fixed version and sha256, to ~/.active-stack/poppler.
// It is never bundled in the binary and never installed system-wide.
package pdftools

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// State is what the panel shows about the tools.
type State string

const (
	Ready       State = "ready"
	Downloading State = "downloading"
	Missing     State = "missing"
	Failed      State = "failed"
	// Unsupported: no download is defined for this system yet.
	Unsupported State = "unsupported"
)

// Reasons of a failed download. They are codes, never a message from the network.
const (
	ReasonDownload = "download"
	ReasonChecksum = "checksum"
	ReasonExtract  = "extract"
	ReasonInstall  = "install"
)

// Status is the JSON of GET and POST /api/v1/chat/pdf-support.
type Status struct {
	State    State  `json:"state"`
	Progress int    `json:"progress"`
	Reason   string `json:"reason,omitempty"`
}

// Source is one pinned build of Poppler for a system: a zip (Windows) or, with
// Lock, the conda-forge packages of conda.go (macOS and Linux).
type Source struct {
	URL     string
	SHA256  string
	Size    int64
	Version string
	// BinDir is the folder with the executables, relative to the install folder.
	BinDir string
	// Executables must exist (as regular files) in BinDir for the tools to be ready.
	Executables []string
	// MaxUnpacked bounds the bytes written while extracting.
	MaxUnpacked int64
	// Lock is the pinned list of locks/<platform>.txt; Size is then the sum of
	// its files and URL, SHA256 and MaxUnpacked are not used.
	Lock string
}

// sources is the list of supported systems. [revisar] Windows uses a pinned zip;
// macOS and Linux the pinned conda-forge packages of locks/ (see conda.go).
var sources = map[string]Source{
	"linux/amd64":  condaSource("linux-64", condaPoppler),
	"linux/arm64":  condaSource("linux-aarch64", condaPoppler),
	"darwin/amd64": condaSource("osx-64", condaPoppler),
	"darwin/arm64": condaSource("osx-arm64", condaPoppler),
	"windows/amd64": {
		URL:         "https://github.com/oschwartz10612/poppler-windows/releases/download/v26.09.0-0/Release-26.09.0-0.zip",
		SHA256:      "7a6f256a0ddf7536182246a5733331bf4677cbcc34f4663774947ad34556c8d0",
		Size:        43_709_956,
		Version:     "26.09.0-0",
		BinDir:      filepath.Join("Library", "bin"),
		Executables: []string{"pdftoppm.exe", "pdfinfo.exe"},
		MaxUnpacked: 300 << 20,
	},
}

// condaPoppler is the Poppler version of the locks.
const condaPoppler = "26.12.0"

// Tools downloads and locates Poppler. Its zero value is not usable: use New.
type Tools struct {
	root   string
	source *Source
	client *http.Client
	// life ends a download when the panel shuts down.
	life   context.Context
	cancel context.CancelFunc

	mu       sync.Mutex
	state    State
	progress int
	reason   string
	running  *run
}

type run struct{ done chan struct{} }

// New uses the pinned source of this system under home/.active-stack/poppler.
func New(home string) *Tools {
	var source *Source
	if s, ok := sources[runtime.GOOS+"/"+runtime.GOARCH]; ok {
		source = &s
	}
	return newTools(home, source, nil)
}

func newTools(home string, source *Source, client *http.Client) *Tools {
	if client == nil {
		client = defaultClient()
	}
	life, cancel := context.WithCancel(context.Background())
	t := &Tools{root: filepath.Join(home, ".active-stack", "poppler"), source: source, client: client, life: life, cancel: cancel}
	t.state = Missing
	if source == nil || home == "" {
		t.state, t.source = Unsupported, nil
	}
	return t
}

func defaultClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 30 * time.Second
	return &http.Client{Transport: transport, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		// Never follow a redirect from https to plain http, and never loop.
		if len(via) >= 5 || (via[0].URL.Scheme == "https" && req.URL.Scheme != "https") {
			return errors.New("redirect refused")
		}
		return nil
	}}
}

// Close stops a download in progress.
func (t *Tools) Close() {
	if t != nil {
		t.cancel()
	}
}

func (t *Tools) installDir() string { return filepath.Join(t.root, t.source.Version) }

// installed says whether the executables are really on disk, so a folder the
// person deleted shows as missing.
func (t *Tools) installed() bool {
	for _, name := range t.source.Executables {
		info, err := os.Lstat(filepath.Join(t.installDir(), t.source.BinDir, name))
		if err != nil || !info.Mode().IsRegular() {
			return false
		}
	}
	if t.source.Lock != "" {
		// A conda install is used only once it finished (see installConda).
		if info, err := os.Lstat(filepath.Join(t.installDir(), completeMarker)); err != nil || !info.Mode().IsRegular() {
			return false
		}
	}
	return true
}

// Status reports the current state without waiting.
func (t *Tools) Status() Status {
	if t == nil {
		return Status{State: Unsupported}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.state != Unsupported && t.state != Downloading {
		switch {
		case t.installed():
			t.state, t.progress, t.reason = Ready, 0, ""
		case t.state == Ready:
			t.state = Missing
		}
	}
	return Status{State: t.state, Progress: t.progress, Reason: t.reason}
}

// BinDir is the folder to put in front of PATH, or "" unless the tools are ready.
func (t *Tools) BinDir() string {
	if t == nil || t.Status().State != Ready {
		return ""
	}
	return filepath.Join(t.installDir(), t.source.BinDir)
}

// Start begins the download in the background when the tools are missing or a
// previous try failed, and returns the status at once. Calling it while a
// download runs, or when the tools are ready, changes nothing.
func (t *Tools) Start() Status {
	if t == nil || t.Status().State == Unsupported {
		return Status{State: Unsupported}
	}
	t.claim()
	return t.Status()
}

// Ensure makes the tools ready and waits for it. Concurrent calls share one
// download; a ready install returns at once. ctx only ends the wait of this
// caller: the download itself stops with Close.
func (t *Tools) Ensure(ctx context.Context) Status {
	if t == nil || t.Status().State == Unsupported {
		return Status{State: Unsupported}
	}
	if r := t.claim(); r != nil {
		select {
		case <-r.done:
		case <-ctx.Done():
		}
	}
	return t.Status()
}

// claim returns the download in progress, starting one when the tools are not
// ready. It returns nil when they are ready.
func (t *Tools) claim() *run {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.running != nil {
		return t.running
	}
	if t.installed() {
		t.state, t.progress, t.reason = Ready, 0, ""
		return nil
	}
	r := &run{done: make(chan struct{})}
	t.running = r
	t.state, t.progress, t.reason = Downloading, 0, ""
	go func() {
		err := t.install(t.life)
		t.mu.Lock()
		t.running = nil
		if err == nil {
			t.state, t.progress, t.reason = Ready, 0, ""
		} else {
			t.state, t.progress, t.reason = Failed, 0, reasonOf(err)
		}
		t.mu.Unlock()
		close(r.done)
	}()
	return r
}

type reasonError struct {
	reason string
	err    error
}

func (e *reasonError) Error() string { return e.reason + ": " + e.err.Error() }
func (e *reasonError) Unwrap() error { return e.err }

func fail(reason string, err error) error { return &reasonError{reason, err} }

func reasonOf(err error) string {
	var r *reasonError
	if errors.As(err, &r) {
		return r.reason
	}
	return ReasonInstall
}

func (t *Tools) setProgress(done int64) {
	percent := int(done * 100 / t.source.Size)
	t.mu.Lock()
	t.progress = min(percent, 99)
	t.mu.Unlock()
}

// install downloads, checks and unpacks into a staging folder, then renames it.
// A conda install goes its own way (installConda) from the same staging folder.
func (t *Tools) install(ctx context.Context) error {
	if err := os.MkdirAll(t.root, 0o700); err != nil {
		return fail(ReasonInstall, err)
	}
	// A staging folder left by a crash is never reused.
	if old, _ := filepath.Glob(filepath.Join(t.root, ".stage-*")); len(old) != 0 {
		for _, path := range old {
			_ = os.RemoveAll(path)
		}
	}
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		return fail(ReasonInstall, err)
	}
	stage := filepath.Join(t.root, ".stage-"+hex.EncodeToString(random[:]))
	defer os.RemoveAll(stage)
	if err := os.Mkdir(stage, 0o700); err != nil {
		return fail(ReasonInstall, err)
	}
	if t.source.Lock != "" {
		return t.installConda(ctx, stage)
	}
	archive, err := os.CreateTemp(t.root, ".download-*.zip")
	if err != nil {
		return fail(ReasonInstall, err)
	}
	defer os.Remove(archive.Name())
	if err := t.fetch(ctx, t.source.URL, t.source.SHA256, t.source.Size, archive, new(int64)); err != nil {
		archive.Close()
		return err
	}
	if err := archive.Close(); err != nil {
		return fail(ReasonInstall, err)
	}
	unpacked := filepath.Join(stage, "files")
	if err := os.Mkdir(unpacked, 0o700); err != nil {
		return fail(ReasonInstall, err)
	}
	if err := extractZip(archive.Name(), unpacked, t.source.MaxUnpacked); err != nil {
		return fail(ReasonExtract, err)
	}
	for _, name := range t.source.Executables {
		if info, err := os.Lstat(filepath.Join(unpacked, t.source.BinDir, name)); err != nil || !info.Mode().IsRegular() {
			return fail(ReasonExtract, fmt.Errorf("%s missing from the package", name))
		}
	}
	// A folder without the executables is a broken earlier install.
	if err := os.RemoveAll(t.installDir()); err != nil {
		return fail(ReasonInstall, err)
	}
	if err := os.Rename(unpacked, t.installDir()); err != nil {
		return fail(ReasonInstall, err)
	}
	return nil
}

// fetch copies one pinned file into file, bounded by its size, and checks the
// sha256 before anything is unpacked. done counts the bytes of the whole
// install, for the progress.
func (t *Tools) fetch(ctx context.Context, link, sum string, size int64, file *os.File, done *int64) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return fail(ReasonDownload, err)
	}
	resp, err := t.client.Do(req)
	if err != nil {
		return fail(ReasonDownload, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.ContentLength > size {
		return fail(ReasonDownload, fmt.Errorf("status %d, length %d", resp.StatusCode, resp.ContentLength))
	}
	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(file, hash, progressWriter{t, done}), io.LimitReader(resp.Body, size+1))
	if err != nil {
		return fail(ReasonDownload, err)
	}
	if written != size {
		return fail(ReasonChecksum, fmt.Errorf("size %d, expected %d", written, size))
	}
	if hex.EncodeToString(hash.Sum(nil)) != sum {
		return fail(ReasonChecksum, errors.New("sha256 differs"))
	}
	return nil
}

type progressWriter struct {
	t    *Tools
	done *int64
}

func (w progressWriter) Write(p []byte) (int, error) {
	*w.done += int64(len(p))
	w.t.setProgress(*w.done)
	return len(p), nil
}

// PlannedBinDir is where BinDir will point once the tools are installed. It is
// the same fixed path whether or not the download finished, and "" on a system
// without a download. The agent's PATH takes it from the start: Claude Code
// looks for pdftoppm by name on every use and only caches a positive result, so
// a chat opened before the download ends finds the tools afterwards.
func (t *Tools) PlannedBinDir() string {
	if t == nil || t.source == nil {
		return ""
	}
	return filepath.Join(t.installDir(), t.source.BinDir)
}
