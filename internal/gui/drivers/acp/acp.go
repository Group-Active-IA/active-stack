// Package acp adapts ACP v1 over stdio to the GUI's common agent interface.
package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

type Driver struct {
	command func(context.Context) *exec.Cmd
}

func NewOpenCode() *Driver { return NewOpenCodeAt("opencode") }

// NewOpenCodeAt uses the executable discovered in the local agent catalog.
func NewOpenCodeAt(binary string) *Driver {
	return &Driver{command: func(ctx context.Context) *exec.Cmd {
		return exec.CommandContext(ctx, binary, "acp")
	}}
}

var _ drivers.AgentDriver = (*Driver)(nil)

func (*Driver) Agent() model.Agent { return model.AgentOpenCode }

func (*Driver) Capabilities() drivers.Capabilities {
	return drivers.Capabilities{Chat: true, Approvals: true, Diff: true, BroadPermissions: true}
}

type wireMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Result  json.RawMessage `json:"result"`
	Error   json.RawMessage `json:"error"`
}

type session struct {
	cancel context.CancelFunc
	closed <-chan struct{}
	stdin  io.WriteCloser
	stdout io.ReadCloser
	cmd    *exec.Cmd
	dir    string

	events chan drivers.Event
	done   chan struct{}
	ready  chan struct{}
	id     string

	actions     sync.Mutex
	mu          sync.Mutex
	writer      sync.Mutex
	eventMu     sync.Mutex
	sequence    uint64
	prompt      uint64
	details     drivers.SessionDetails
	interrupted bool
	permission  *permission
}

func (d *Driver) Start(ctx context.Context, spec drivers.SessionSpec) (drivers.Session, error) {
	if !filepath.IsAbs(spec.Directory) {
		return nil, drivers.ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	life, cancel := context.WithCancel(context.Background())
	cmd := d.command(life)
	cmd.Dir = spec.Directory
	cmd.WaitDelay = 2 * time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, drivers.ErrUnavailable
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		cancel()
		return nil, drivers.ErrUnavailable
	}
	if err := cmd.Start(); err != nil {
		in.Close()
		out.Close()
		cancel()
		return nil, drivers.ErrUnavailable
	}

	s := &session{
		cmd: cmd, dir: spec.Directory, stdin: in, stdout: out, cancel: cancel, closed: life.Done(),
		events: make(chan drivers.Event, 64), done: make(chan struct{}), ready: make(chan struct{}), sequence: 2,
	}
	go s.read(out)
	startup, stop := context.WithTimeout(ctx, 12*time.Second)
	defer stop()
	select {
	case <-startup.Done():
		s.Close()
		return nil, errors.Join(drivers.ErrUnavailable, startup.Err())
	case <-s.done:
		return nil, drivers.ErrUnavailable
	case <-s.ready:
		return s, nil
	}
}

func (s *session) read(stdout io.Reader) {
	defer close(s.done)
	defer func() {
		s.eventMu.Lock()
		defer s.eventMu.Unlock()
		close(s.events)
	}()
	defer s.cmd.Wait()
	defer s.stdin.Close()
	defer s.cancel()

	scan := bufio.NewScanner(stdout)
	scan.Buffer(make([]byte, 32<<10), 1<<20)
	var init struct {
		Version int `json:"protocolVersion"`
		Agent   struct {
			Version string `json:"version"`
		} `json:"agentInfo"`
	}
	if !s.handshake(scan, 1, "initialize", map[string]any{"protocolVersion": 1, "clientCapabilities": map[string]any{}}, &init) || init.Version != 1 || !supportedClient(init.Agent.Version) {
		return
	}
	var start struct {
		SessionID string         `json:"sessionId"`
		Options   []configOption `json:"configOptions"`
	}
	if !s.handshake(scan, 2, "session/new", map[string]any{"cwd": s.dir, "mcpServers": []any{}}, &start) ||
		start.SessionID == "" || !s.setModel(start.Options) {
		return
	}
	s.id = start.SessionID
	close(s.ready)

	var response strings.Builder
	for scan.Scan() {
		var message wireMessage
		if json.Unmarshal(scan.Bytes(), &message) != nil || message.JSONRPC != "2.0" {
			return
		}
		switch {
		case message.Method == "session/request_permission" && validWireID(message.ID):
			if !s.requestPermission(message) {
				return
			}
		case message.Method == "session/update" && len(message.ID) == 0:
			if !s.update(message.Params, &response) {
				s.emit(drivers.Event{Type: "turn.failed", Reason: "terminal_required"})
				return
			}
		case message.Method != "" && validWireID(message.ID):
			if s.write(map[string]any{"id": message.ID, "error": map[string]any{"code": -32601, "message": "Method not supported"}}) != nil {
				return
			}
		case message.Method == "" && validWireID(message.ID):
			s.finish(message, &response)
		}
	}
}

func (s *session) handshake(scan *bufio.Scanner, id uint64, method string, params, result any) bool {
	if s.write(map[string]any{"id": id, "method": method, "params": params}) != nil {
		return false
	}
	for scan.Scan() {
		var message wireMessage
		if json.Unmarshal(scan.Bytes(), &message) != nil || message.JSONRPC != "2.0" {
			return false
		}
		var answerID uint64
		if message.Method == "" && json.Unmarshal(message.ID, &answerID) == nil && answerID == id {
			return len(message.Error) == 0 && json.Unmarshal(message.Result, result) == nil
		}
		if len(message.ID) > 0 {
			return false
		}
	}
	return false
}

type configOption struct {
	Category string `json:"category"`
	Current  string `json:"currentValue"`
}

var modelID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}/[A-Za-z0-9][A-Za-z0-9._+/#:-]{0,127}$`)

func supportedClient(version string) bool {
	major, _, found := strings.Cut(version, ".")
	n, err := strconv.Atoi(major)
	return found && err == nil && n == 2
}

func (s *session) setModel(options []configOption) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.details = drivers.SessionDetails{}
	for _, option := range options {
		if option.Category != "model" {
			continue
		}
		provider, model, _ := strings.Cut(option.Current, "/")
		if !modelID.MatchString(option.Current) || strings.EqualFold(provider, "claude-agent") {
			return false
		}
		s.details = drivers.SessionDetails{Provider: provider, Model: model, Protocol: "ACP 1"}
		return true
	}
	return false
}

func (s *session) Details() drivers.SessionDetails {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.details
}

func (s *session) Events() <-chan drivers.Event { return s.events }

func (s *session) write(msg map[string]any) error {
	s.writer.Lock()
	defer s.writer.Unlock()
	select {
	case <-s.closed:
		return drivers.ErrClosed
	default:
	}
	timer := time.AfterFunc(5*time.Second, func() {
		s.cancel()
		s.stdin.Close()
	})
	defer timer.Stop()
	msg["jsonrpc"] = "2.0"
	if err := json.NewEncoder(s.stdin).Encode(msg); err != nil {
		s.cancel()
		return drivers.ErrClosed
	}
	return nil
}

func (s *session) emit(event drivers.Event) bool {
	s.eventMu.Lock()
	defer s.eventMu.Unlock()
	select {
	case <-s.closed:
		return false
	default:
	}
	// The caller may close the session when the consumer cannot keep up.
	select {
	case <-s.closed:
		return false
	case s.events <- event:
		return true
	default:
		s.cancel()
		return false
	}
}

func (s *session) Close() error {
	s.cancel()
	s.stdin.Close()
	s.stdout.Close()
	<-s.done
	return nil
}
