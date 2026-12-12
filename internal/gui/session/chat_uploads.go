package session

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/pdftools"
)

// Files the person uploads to a chat (PDFs and the text extracted from them)
// live in ~/.active-stack/adjuntos/<chat id>/, outside the project. The agent
// receives paths the server built from ids it generated; the browser never sends
// a path. [revisar] Governance high: this writes to disk from a request body, and
// the folder is made readable to the agent.
//
// Limits (documented in GUI-28): one PDF up to drivers.MaxLocalPDFBytes (100 MiB),
// one text up to drivers.MaxPDFTextBytes (8 MiB), at most
// drivers.MaxLocalFilesPerChat (50) files and drivers.MaxLocalBytesPerChat
// (500 MiB) per chat, and maxConcurrentUploads uploads at once per chat.
const (
	uploadsFolder        = "adjuntos"
	maxConcurrentUploads = 4
	uploadTimeout        = 20 * time.Minute
	maxUploadPages       = 1_000_000
)

var fileIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

type uploadedFile struct {
	name  string
	text  bool
	bytes int64
	path  string
}

// chatUploads is the upload folder of one chat.
type chatUploads struct {
	dir string

	mu       sync.Mutex
	files    map[string]uploadedFile
	total    int64
	inflight int
	closed   bool
}

// ConfigureLocalFiles enables uploads for chats of agents that can read them.
// It deletes every folder a previous run left behind (the panel is a single
// instance per profile, so none of them belongs to a live chat). [revisar] A
// second panel started by hand outside the managed launcher would delete the
// folders of the first.
func (m *Manager) ConfigureLocalFiles(home string) {
	if !filepath.IsAbs(home) {
		return
	}
	root := filepath.Join(home, ".active-stack", uploadsFolder)
	removeOrphanUploads(root)
	tools := pdftools.New(home)
	m.mu.Lock()
	m.uploadsDir, m.pdf = root, tools
	m.mu.Unlock()
}

// StartPDFTools downloads the PDF tools in the background when they are missing.
// The panel calls it once at start; tests never do, so they never use the network.
func (m *Manager) StartPDFTools() {
	m.mu.Lock()
	tools := m.pdf
	m.mu.Unlock()
	if tools.Status().State == pdftools.Missing {
		tools.Start()
	}
}

// removeOrphanUploads deletes the chat folders under root. It never follows a
// link: a symlink is removed as such, not what it points to.
func removeOrphanUploads(root string) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, entry := range entries {
		_ = os.RemoveAll(filepath.Join(root, entry.Name()))
	}
}

// newUploads makes the chat's folder, or returns nil when uploads are off or the
// folder cannot be made (the chat then simply takes no uploads).
func (m *Manager) newUploads(chatID string) *chatUploads {
	m.mu.Lock()
	root := m.uploadsDir
	m.mu.Unlock()
	if root == "" || !fileIDPattern.MatchString(chatID) {
		return nil
	}
	if os.MkdirAll(root, 0o700) != nil {
		return nil
	}
	dir := filepath.Join(root, chatID)
	// Mkdir, not MkdirAll: a folder that already exists is never reused.
	if os.Mkdir(dir, 0o700) != nil {
		return nil
	}
	return &chatUploads{dir: dir, files: make(map[string]uploadedFile)}
}

// remove deletes the folder and refuses later uploads. It is safe on nil and
// runs more than once.
func (u *chatUploads) remove() {
	if u == nil {
		return
	}
	u.mu.Lock()
	u.closed = true
	u.files = map[string]uploadedFile{}
	u.mu.Unlock()
	_ = os.RemoveAll(u.dir)
}

// pdfBinDir is the folder of the PDF tools to put first in the agent's PATH. It is
// the final folder even before the download ends (see PlannedBinDir).
func (m *Manager) pdfBinDir() string {
	m.mu.Lock()
	tools := m.pdf
	m.mu.Unlock()
	return tools.PlannedBinDir()
}

// markPageImages records on each file whether the PDF tools are ready now. The
// agent's PATH already points at their folder, so a chat opened before the
// install can use them; it only has to be told.
func (m *Manager) markPageImages(files []drivers.LocalFile) {
	m.mu.Lock()
	tools := m.pdf
	m.mu.Unlock()
	dir := tools.BinDir()
	for i := range files {
		files[i].PDFTools = dir
	}
}

// acceptsUploads says whether the chat can read uploaded files right now.
func (c *chat) acceptsUploads() bool {
	if c.uploads == nil || !c.capabilities.LocalFiles {
		return false
	}
	if s, ok := c.session.(drivers.LocalFilesSession); ok {
		return s.AcceptsLocalFiles()
	}
	return true
}

func newFileID() (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(random[:]), nil
}

func validUploadName(name string) bool {
	trimmed := strings.TrimSpace(name)
	return trimmed != "" && len(trimmed) <= 200 && utf8.ValidString(trimmed) && !strings.ContainsFunc(trimmed, unicode.IsControl)
}

func writeCode(w http.ResponseWriter, status int, body map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// serveUpload handles POST /api/v1/chat/upload?projectId&id&name&kind=pdf|text.
// The body is binary and goes straight to a temporary file in the chat's folder
// (never held whole in memory, except the small text), then is renamed.
func (m *Manager) serveUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	kind, name := q.Get("kind"), strings.TrimSpace(q.Get("name"))
	limit := int64(drivers.MaxLocalPDFBytes)
	if kind == "text" {
		limit = drivers.MaxPDFTextBytes
	} else if kind != "pdf" {
		writeReply(w, nil, ErrInvalid)
		return
	}
	if !validUploadName(name) {
		writeReply(w, nil, ErrInvalid)
		return
	}
	c, err := m.getChat(q.Get("projectId"), q.Get("id"))
	if err != nil {
		writeReply(w, nil, err)
		return
	}
	u := c.uploads
	if !c.acceptsUploads() {
		writeCode(w, http.StatusConflict, map[string]any{"code": "unsupported"})
		return
	}
	if r.ContentLength > limit {
		writeCode(w, http.StatusRequestEntityTooLarge, map[string]any{"code": "too_large", "limit": limit})
		return
	}
	if !u.reserve() {
		writeCode(w, http.StatusConflict, map[string]any{"code": "busy"})
		return
	}
	defer u.release()
	if full, limit := u.full(); full {
		writeCode(w, http.StatusRequestEntityTooLarge, map[string]any{"code": "chat_full", "limit": limit})
		return
	}
	// The server's 15 s read timeout is meant for small JSON bodies.
	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(uploadTimeout))
	file, err := u.receive(http.MaxBytesReader(w, r.Body, limit), kind == "text", name)
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		writeCode(w, http.StatusRequestEntityTooLarge, map[string]any{"code": "too_large", "limit": limit})
	case errors.Is(err, errChatFull):
		_, cap := u.full()
		writeCode(w, http.StatusRequestEntityTooLarge, map[string]any{"code": "chat_full", "limit": cap})
	case errors.Is(err, ErrInvalid):
		writeReply(w, nil, ErrInvalid)
	case errors.Is(err, ErrNotFound):
		writeReply(w, nil, ErrNotFound)
	case err != nil:
		writeReply(w, nil, ErrUnavailable)
	default:
		writeReply(w, map[string]any{"fileId": file.id, "name": file.name, "bytes": file.bytes}, nil)
	}
}

var errChatFull = errors.New("chat upload folder is full")

type receivedFile struct {
	id, name string
	bytes    int64
}

func (u *chatUploads) reserve() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.closed || u.inflight >= maxConcurrentUploads {
		return false
	}
	u.inflight++
	return true
}

func (u *chatUploads) release() {
	u.mu.Lock()
	u.inflight--
	u.mu.Unlock()
}

// full reports whether the chat reached its file count or byte limit, and the
// byte limit for the answer.
func (u *chatUploads) full() (bool, int64) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return len(u.files) >= drivers.MaxLocalFilesPerChat || u.total >= drivers.MaxLocalBytesPerChat, drivers.MaxLocalBytesPerChat
}

// receive stores body as a new file. A PDF must start with "%PDF-"; a text must
// be UTF-8 without NUL bytes. Nothing stays on disk unless it was accepted.
func (u *chatUploads) receive(body io.Reader, text bool, name string) (receivedFile, error) {
	id, err := newFileID()
	if err != nil {
		return receivedFile{}, err
	}
	extension := ".pdf"
	if text {
		extension = ".txt"
	}
	// A lost folder (deleted by hand) is made again only while the chat is open.
	u.mu.Lock()
	closed := u.closed
	u.mu.Unlock()
	if closed {
		return receivedFile{}, ErrNotFound
	}
	if err := os.MkdirAll(u.dir, 0o700); err != nil {
		return receivedFile{}, err
	}
	// CreateTemp makes a new file with mode 0600 and never opens an existing one.
	tmp, err := os.CreateTemp(u.dir, ".upload-*")
	if err != nil {
		return receivedFile{}, err
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.Remove(tmp.Name())
		}
	}()
	var size int64
	if text {
		data, err := io.ReadAll(body)
		if err != nil {
			_ = tmp.Close()
			return receivedFile{}, err
		}
		if len(data) == 0 || !utf8.Valid(data) || containsNUL(data) {
			_ = tmp.Close()
			return receivedFile{}, ErrInvalid
		}
		n, err := tmp.Write(data)
		size = int64(n)
		if err != nil {
			_ = tmp.Close()
			return receivedFile{}, err
		}
	} else {
		var head [5]byte
		if _, err := io.ReadFull(body, head[:]); err != nil {
			_ = tmp.Close()
			if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
				return receivedFile{}, ErrInvalid
			}
			return receivedFile{}, err
		}
		if string(head[:]) != "%PDF-" {
			_ = tmp.Close()
			return receivedFile{}, ErrInvalid
		}
		if _, err := tmp.Write(head[:]); err != nil {
			_ = tmp.Close()
			return receivedFile{}, err
		}
		n, err := io.Copy(tmp, body)
		size = n + int64(len(head))
		if err != nil {
			_ = tmp.Close()
			return receivedFile{}, err
		}
	}
	if err := tmp.Close(); err != nil {
		return receivedFile{}, err
	}
	final := filepath.Join(u.dir, id+extension)
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.closed {
		return receivedFile{}, ErrNotFound
	}
	if len(u.files) >= drivers.MaxLocalFilesPerChat || u.total+size > drivers.MaxLocalBytesPerChat {
		return receivedFile{}, errChatFull
	}
	if err := os.Rename(tmp.Name(), final); err != nil {
		return receivedFile{}, err
	}
	keep = true
	u.files[id] = uploadedFile{name: name, text: text, bytes: size, path: final}
	u.total += size
	return receivedFile{id: id, name: name, bytes: size}, nil
}

func containsNUL(data []byte) bool {
	for _, b := range data {
		if b == 0 {
			return true
		}
	}
	return false
}

// uploadRef is one entry of "uploads" in /chat/send.
type uploadRef struct {
	FileID     string `json:"fileId"`
	TextFileID string `json:"textFileId"`
	Pages      int    `json:"pages"`
}

// resolve turns the ids of a message into paths inside the chat's folder. Any
// unknown, repeated or mistyped id fails the whole message.
func (u *chatUploads) resolve(refs []uploadRef) ([]drivers.LocalFile, error) {
	if len(refs) == 0 {
		return nil, nil
	}
	if u == nil || len(refs) > drivers.MaxMessageLocalFiles {
		return nil, ErrInvalid
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	seen := make(map[string]bool)
	out := make([]drivers.LocalFile, 0, len(refs))
	for _, ref := range refs {
		pdf, ok := u.files[ref.FileID]
		if !fileIDPattern.MatchString(ref.FileID) || !ok || pdf.text || seen[ref.FileID] ||
			ref.Pages < 0 || ref.Pages > maxUploadPages || u.closed {
			return nil, ErrInvalid
		}
		seen[ref.FileID] = true
		file := drivers.LocalFile{Name: pdf.name, Path: pdf.path, Pages: ref.Pages, Bytes: int(pdf.bytes)}
		if ref.TextFileID != "" {
			text, ok := u.files[ref.TextFileID]
			if !fileIDPattern.MatchString(ref.TextFileID) || !ok || !text.text || seen[ref.TextFileID] {
				return nil, ErrInvalid
			}
			seen[ref.TextFileID] = true
			file.TextPath = text.path
		}
		out = append(out, file)
	}
	return out, nil
}

// servePDFSupport reports (GET) or starts and reports (POST) the download of the
// PDF tools. Any previous failure is retried by the POST.
func (m *Manager) servePDFSupport(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	tools := m.pdf
	m.mu.Unlock()
	switch r.Method {
	case http.MethodGet:
		writeReply(w, tools.Status(), nil)
	case http.MethodPost:
		writeReply(w, tools.Start(), nil)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	}
}
