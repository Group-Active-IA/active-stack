package session

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/pdftools"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

type uploadDriver struct {
	attachmentDriver
	local bool
	spec  drivers.SessionSpec
}

func (d *uploadDriver) Capabilities() drivers.Capabilities {
	return drivers.Capabilities{Chat: true, LocalFiles: d.local, Attachments: []string{drivers.MediaPNG}}
}

func (d *uploadDriver) Start(ctx context.Context, spec drivers.SessionSpec) (drivers.Session, error) {
	d.spec = spec
	return d.attachmentDriver.Start(ctx, spec)
}

func uploadFixture(t *testing.T, local bool) (*Manager, *uploadDriver, string, string) {
	t.Helper()
	d := &uploadDriver{attachmentDriver: attachmentDriver{agent: model.AgentClaude}, local: local}
	m, id := startUploadChat(t, d)
	return m, d, id, m.uploadsDir
}

func startUploadChat(t *testing.T, d *uploadDriver) (*Manager, string) {
	t.Helper()
	m := NewManager(workspaceResolver{t.TempDir()}, nil)
	m.uploadsDir = filepath.Join(t.TempDir(), "adjuntos")
	t.Cleanup(m.Close)
	m.AddDriver(d)
	reply := httptest.NewRecorder()
	m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/start",
		strings.NewReader(`{"projectId":"project","agent":"claude","directoryChoice":"current"}`)))
	var started struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(reply.Body.Bytes(), &started); err != nil || started.ID == "" {
		t.Fatalf("start = %d %s", reply.Code, reply.Body)
	}
	return m, started.ID
}

func upload(m *Manager, id, kind, name string, body []byte) *httptest.ResponseRecorder {
	reply := httptest.NewRecorder()
	url := "/api/v1/chat/upload?projectId=project&id=" + id + "&kind=" + kind + "&name=" + name
	m.ServeChat(reply, httptest.NewRequest(http.MethodPost, url, bytes.NewReader(body)))
	return reply
}

func uploaded(t *testing.T, reply *httptest.ResponseRecorder) (id string, bytes int64) {
	t.Helper()
	var got struct {
		FileID string `json:"fileId"`
		Name   string `json:"name"`
		Bytes  int64  `json:"bytes"`
	}
	if reply.Code != http.StatusOK || json.Unmarshal(reply.Body.Bytes(), &got) != nil || got.FileID == "" {
		t.Fatalf("upload = %d %s", reply.Code, reply.Body)
	}
	return got.FileID, got.Bytes
}

func TestUploadStreamsALargePDFToTheChatFolder(t *testing.T) {
	m, d, id, root := uploadFixture(t, true)
	if d.spec.FilesDir != filepath.Join(root, id) {
		t.Fatalf("FilesDir = %q", d.spec.FilesDir)
	}
	pdf := append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte("x"), 30<<20)...)
	fileID, size := uploaded(t, upload(m, id, "pdf", "informe.pdf", pdf))
	if size != int64(len(pdf)) {
		t.Fatalf("bytes = %d", size)
	}
	stored, err := os.ReadFile(filepath.Join(root, id, fileID+".pdf"))
	if err != nil || !bytes.Equal(stored, pdf) {
		t.Fatalf("stored file differs: %v", err)
	}
	left, _ := filepath.Glob(filepath.Join(root, id, ".upload-*"))
	if len(left) != 0 {
		t.Fatalf("temporary files left: %v", left)
	}
	// The name the browser sent is a label; the file name is the server's.
	if strings.Contains(fileID, "informe") {
		t.Fatal("the file id must not come from the name")
	}
}

func TestUploadRefusesWhatIsNotAcceptable(t *testing.T) {
	m, _, id, root := uploadFixture(t, true)
	cases := map[string]struct {
		kind, name string
		body       []byte
		want       int
	}{
		"not a pdf":    {"pdf", "a.pdf", []byte("MZ\x90 not a pdf"), http.StatusBadRequest},
		"short":        {"pdf", "a.pdf", []byte("%PD"), http.StatusBadRequest},
		"nul in text":  {"text", "a.pdf.txt", []byte("a\x00b"), http.StatusBadRequest},
		"bad utf8":     {"text", "a.pdf.txt", []byte{0xff, 0xfe}, http.StatusBadRequest},
		"empty text":   {"text", "a.pdf.txt", nil, http.StatusBadRequest},
		"kind":         {"exe", "a.exe", []byte("%PDF-"), http.StatusBadRequest},
		"empty name":   {"pdf", "%20", []byte("%PDF-1"), http.StatusBadRequest},
		"control name": {"pdf", "a%0A.pdf", []byte("%PDF-1"), http.StatusBadRequest},
		"long name":    {"pdf", strings.Repeat("a", 201), []byte("%PDF-1"), http.StatusBadRequest},
		"text too big": {"text", "a.pdf.txt", bytes.Repeat([]byte("a"), drivers.MaxPDFTextBytes+1), http.StatusRequestEntityTooLarge},
	}
	for name, c := range cases {
		if reply := upload(m, id, c.kind, c.name, c.body); reply.Code != c.want {
			t.Errorf("%s = %d %s", name, reply.Code, reply.Body)
		}
	}
	entries, _ := os.ReadDir(filepath.Join(root, id))
	if len(entries) != 0 {
		t.Fatalf("refused uploads left %d files", len(entries))
	}
	reply := upload(m, id, "text", "a.pdf.txt", bytes.Repeat([]byte("a"), drivers.MaxPDFTextBytes+1))
	var body struct {
		Code  string `json:"code"`
		Limit int64  `json:"limit"`
	}
	if json.Unmarshal(reply.Body.Bytes(), &body) != nil || body.Code != "too_large" || body.Limit != drivers.MaxPDFTextBytes {
		t.Fatalf("413 body = %s", reply.Body)
	}
	if reply := upload(m, "0123456789abcdef0123456789abcdef", "pdf", "a.pdf", []byte("%PDF-1")); reply.Code != http.StatusNotFound {
		t.Fatalf("unknown chat = %d", reply.Code)
	}
}

func TestUploadIsUnsupportedWhenTheAgentCannotReadFiles(t *testing.T) {
	m, _, id, _ := uploadFixture(t, false)
	reply := upload(m, id, "pdf", "a.pdf", []byte("%PDF-1"))
	if reply.Code != http.StatusConflict || !strings.Contains(reply.Body.String(), `"unsupported"`) {
		t.Fatalf("reply = %d %s", reply.Code, reply.Body)
	}
}

func TestUploadLimitsPerChat(t *testing.T) {
	m, _, id, _ := uploadFixture(t, true)
	for i := 0; i < drivers.MaxLocalFilesPerChat; i++ {
		uploaded(t, upload(m, id, "text", "a.pdf.txt", []byte("hola")))
	}
	reply := upload(m, id, "text", "a.pdf.txt", []byte("hola"))
	if reply.Code != http.StatusRequestEntityTooLarge || !strings.Contains(reply.Body.String(), "chat_full") {
		t.Fatalf("over the file count = %d %s", reply.Code, reply.Body)
	}
}

func TestSendResolvesUploadsInsideTheChatFolder(t *testing.T) {
	m, d, id, root := uploadFixture(t, true)
	pdf, _ := uploaded(t, upload(m, id, "pdf", "informe.pdf", []byte("%PDF-1.7 body")))
	text, _ := uploaded(t, upload(m, id, "text", "informe.pdf.txt", []byte("texto")))
	send := func(uploads string) *httptest.ResponseRecorder {
		reply := httptest.NewRecorder()
		m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/send",
			strings.NewReader(`{"projectId":"project","id":"`+id+`","text":"leelo","uploads":[`+uploads+`]}`)))
		return reply
	}
	if reply := send(`{"fileId":"` + pdf + `","textFileId":"` + text + `","pages":0}`); reply.Code != http.StatusNoContent {
		t.Fatalf("send = %d %s", reply.Code, reply.Body)
	}
	sent := d.session.sent
	if len(sent) != 1 || len(sent[0].Files) != 1 {
		t.Fatalf("sent = %+v", sent)
	}
	f := sent[0].Files[0]
	if f.Name != "informe.pdf" || f.Pages != 0 || f.Path != filepath.Join(root, id, pdf+".pdf") || f.TextPath != filepath.Join(root, id, text+".txt") {
		t.Fatalf("file = %+v", f)
	}
	for name, uploads := range map[string]string{
		"unknown id":     `{"fileId":"00000000000000000000000000000000"}`,
		"a path":         `{"fileId":"..\\..\\x"}`,
		"text as pdf":    `{"fileId":"` + text + `"}`,
		"pdf as text":    `{"fileId":"` + pdf + `","textFileId":"` + pdf + `"}`,
		"repeated":       `{"fileId":"` + pdf + `"},{"fileId":"` + pdf + `"}`,
		"negative pages": `{"fileId":"` + pdf + `","pages":-1}`,
	} {
		if reply := send(uploads); reply.Code != http.StatusBadRequest {
			t.Errorf("%s = %d %s", name, reply.Code, reply.Body)
		}
	}
	if len(d.session.sent) != 1 {
		t.Fatal("a refused message reached the agent")
	}
}

func TestSendWithUploadsIsRefusedWhenTheAgentCannotReadThem(t *testing.T) {
	m, d, id, _ := uploadFixture(t, false)
	reply := httptest.NewRecorder()
	m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/send",
		strings.NewReader(`{"projectId":"project","id":"`+id+`","text":"x","uploads":[{"fileId":"00000000000000000000000000000000"}]}`)))
	if reply.Code != http.StatusBadRequest || len(d.session.sent) != 0 {
		t.Fatalf("reply = %d", reply.Code)
	}
	// Uploads are accepted only by /chat/send.
	reply = httptest.NewRecorder()
	m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/config",
		strings.NewReader(`{"projectId":"project","id":"`+id+`","uploads":[]}`)))
	reply2 := httptest.NewRecorder()
	m.ServeChat(reply2, httptest.NewRequest(http.MethodPost, "/api/v1/chat/config",
		strings.NewReader(`{"projectId":"project","id":"`+id+`","uploads":[{"fileId":"x"}]}`)))
	if reply2.Code != http.StatusBadRequest {
		t.Fatalf("config with uploads = %d", reply2.Code)
	}
}

func TestChatFolderIsRemovedWhenTheChatEndsAndOrphansAtStart(t *testing.T) {
	m, _, id, root := uploadFixture(t, true)
	uploaded(t, upload(m, id, "pdf", "a.pdf", []byte("%PDF-1")))
	dir := filepath.Join(root, id)
	if _, err := os.Stat(dir); err != nil {
		t.Fatal(err)
	}
	reply := httptest.NewRecorder()
	m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/close",
		strings.NewReader(`{"projectId":"project","id":"`+id+`"}`)))
	if reply.Code != http.StatusNoContent {
		t.Fatalf("close = %d", reply.Code)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("the folder survived the chat: %v", err)
	}

	// A crash leaves folders behind; the next start deletes them, links included.
	home := t.TempDir()
	orphans := filepath.Join(home, ".active-stack", uploadsFolder)
	outside := filepath.Join(t.TempDir(), "keep.txt")
	if err := os.WriteFile(outside, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(orphans, "old"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(orphans, "old", "x.pdf"), []byte("%PDF-"), 0o600); err != nil {
		t.Fatal(err)
	}
	if os.Symlink(outside, filepath.Join(orphans, "old", "link")) == nil {
		t.Log("symlink created")
	}
	other := NewManager(workspaceResolver{t.TempDir()}, nil)
	t.Cleanup(other.Close)
	other.ConfigureLocalFiles(home)
	if entries, _ := os.ReadDir(orphans); len(entries) != 0 {
		t.Fatalf("orphans left: %v", entries)
	}
	if data, err := os.ReadFile(outside); err != nil || string(data) != "mine" {
		t.Fatal("a link was followed while deleting")
	}
}

func TestPDFSupportEndpoint(t *testing.T) {
	m := NewManager(workspaceResolver{t.TempDir()}, nil)
	t.Cleanup(m.Close)
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		reply := httptest.NewRecorder()
		m.ServeChat(reply, httptest.NewRequest(method, "/api/v1/chat/pdf-support", nil))
		if reply.Code != http.StatusOK || !strings.Contains(reply.Body.String(), `"state":"unsupported"`) {
			t.Fatalf("%s = %d %s", method, reply.Code, reply.Body)
		}
	}
	reply := httptest.NewRecorder()
	m.ServeChat(reply, httptest.NewRequest(http.MethodPut, "/api/v1/chat/pdf-support", nil))
	if reply.Code != http.StatusMethodNotAllowed {
		t.Fatalf("PUT = %d", reply.Code)
	}
}

func TestAgentPathGetsThePlannedToolsFolderBeforeTheDownloadEnds(t *testing.T) {
	d := &uploadDriver{attachmentDriver: attachmentDriver{agent: model.AgentClaude}, local: true}
	m := NewManager(workspaceResolver{t.TempDir()}, nil)
	m.uploadsDir = filepath.Join(t.TempDir(), "adjuntos")
	m.pdf = pdftools.New(t.TempDir()) // nothing downloaded, and the test never starts it
	t.Cleanup(m.Close)
	m.AddDriver(d)
	reply := httptest.NewRecorder()
	m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/start",
		strings.NewReader(`{"projectId":"project","agent":"claude","directoryChoice":"current"}`)))
	if reply.Code != http.StatusOK {
		t.Fatalf("start = %d %s", reply.Code, reply.Body)
	}
	want := m.pdf.PlannedBinDir()
	if m.pdf.BinDir() != "" || d.spec.PathPrefix != want {
		t.Fatalf("PathPrefix = %q, want %q (not ready: BinDir %q)", d.spec.PathPrefix, want, m.pdf.BinDir())
	}
	if m.pdf.Status().State == "unsupported" && want != "" {
		t.Fatal("an unsupported system must add nothing")
	}
}
