package session

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

type sentFiles struct {
	*approvalFixture
	sent []drivers.Message
}

func (s *sentFiles) Send(_ context.Context, msg drivers.Message) error {
	s.sent = append(s.sent, msg)
	return nil
}

type attachmentDriver struct {
	agent   model.Agent
	media   []string
	session *sentFiles
}

func (d *attachmentDriver) Agent() model.Agent { return d.agent }
func (d *attachmentDriver) Capabilities() drivers.Capabilities {
	return drivers.Capabilities{Chat: true, Attachments: d.media}
}
func (d *attachmentDriver) Start(context.Context, drivers.SessionSpec) (drivers.Session, error) {
	d.session = &sentFiles{approvalFixture: &approvalFixture{events: make(chan drivers.Event)}}
	return d.session, nil
}

func startAttachmentChat(t *testing.T, d *attachmentDriver) (*Manager, string) {
	t.Helper()
	m := NewManager(workspaceResolver{t.TempDir()}, nil)
	t.Cleanup(m.Close)
	m.AddDriver(d)
	reply := httptest.NewRecorder()
	m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/start",
		strings.NewReader(`{"projectId":"project","agent":"`+string(d.agent)+`","directoryChoice":"current"}`)))
	var started struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(reply.Body.Bytes(), &started); err != nil || started.ID == "" {
		t.Fatalf("start = %d %s", reply.Code, reply.Body)
	}
	return m, started.ID
}

func sendFile(m *Manager, id, file string) *httptest.ResponseRecorder {
	reply := httptest.NewRecorder()
	m.ServeChat(reply, httptest.NewRequest(http.MethodPost, "/api/v1/chat/send",
		strings.NewReader(`{"projectId":"project","id":"`+id+`","text":"resumilo","attachments":[`+file+`]}`)))
	return reply
}

func TestChatSendsPDFTextOnlyToAnAgentThatDeclaresIt(t *testing.T) {
	text := base64.StdEncoding.EncodeToString([]byte("Texto del PDF"))
	flagged := `{"name":"libro.pdf","data":"` + text + `","pdfText":true}`

	claude := &attachmentDriver{agent: model.AgentClaude, media: []string{drivers.MediaPDF, drivers.MediaPDFText}}
	m, id := startAttachmentChat(t, claude)
	if reply := sendFile(m, id, flagged); reply.Code != http.StatusNoContent {
		t.Fatalf("claude = %d %s", reply.Code, reply.Body)
	}
	if len(claude.session.sent) != 1 || claude.session.sent[0].Attachments[0].MediaType != drivers.MediaPDFText ||
		string(claude.session.sent[0].Attachments[0].Data) != "Texto del PDF" {
		t.Fatalf("sent = %+v", claude.session.sent)
	}
	// Without the flag the same bytes are not a known file.
	if reply := sendFile(m, id, `{"name":"libro.pdf","data":"`+text+`"}`); reply.Code != http.StatusBadRequest {
		t.Fatalf("unflagged = %d %s", reply.Code, reply.Body)
	}

	other := &attachmentDriver{agent: model.AgentCodex, media: []string{drivers.MediaPNG, drivers.MediaJPEG}}
	m, id = startAttachmentChat(t, other)
	if reply := sendFile(m, id, flagged); reply.Code != http.StatusConflict || len(other.session.sent) != 0 {
		t.Fatalf("other agent = %d %s, sent = %d", reply.Code, reply.Body, len(other.session.sent))
	}
}

func TestChatSendAcceptsAPDFUpToTheDocumentLimit(t *testing.T) {
	claude := &attachmentDriver{agent: model.AgentClaude, media: []string{drivers.MediaPDF}}
	m, id := startAttachmentChat(t, claude)
	pdf := append([]byte("%PDF-"), make([]byte, drivers.MaxDocumentBytes-5)...)
	file := `{"name":"grande.pdf","data":"` + base64.StdEncoding.EncodeToString(pdf) + `"}`
	if reply := sendFile(m, id, file); reply.Code != http.StatusNoContent || len(claude.session.sent) != 1 {
		t.Fatalf("reply = %d %s", reply.Code, reply.Body)
	}
	file = `{"name":"grande.pdf","data":"` + base64.StdEncoding.EncodeToString(append(pdf, 0)) + `"}`
	if reply := sendFile(m, id, file); reply.Code != http.StatusBadRequest {
		t.Fatalf("over the limit = %d %s", reply.Code, reply.Body)
	}
}
