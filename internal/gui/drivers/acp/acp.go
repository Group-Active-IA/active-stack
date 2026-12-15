// Package acp adapts ACP v1 over stdio to the GUI's common agent interface.
package acp

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

type Driver struct {
	command              func(context.Context) *exec.Cmd
	modelForVerification string
	verificationResult   chan error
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
	cancel               context.CancelFunc
	closed               <-chan struct{}
	stdin                io.WriteCloser
	stdout               io.ReadCloser
	cmd                  *exec.Cmd
	dir                  string
	modelForVerification string

	events chan drivers.Event
	done   chan struct{}

	id string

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

// NewConversation saves an empty conversation for directory and returns its id,
// so a terminal can open it knowing which one it is.
func (d *Driver) NewConversation(ctx context.Context, directory string) (string, error) {
	started, err := d.Start(ctx, drivers.SessionSpec{Directory: directory})
	if err != nil {
		return "", err
	}
	defer started.Close()
	s, ok := started.(*session)
	if !ok {
		return "", drivers.ErrProtocol
	}
	return s.id, nil
}

func (d *Driver) Start(ctx context.Context, spec drivers.SessionSpec) (drivers.Session, error) {
	if !filepath.IsAbs(spec.Directory) {
		return nil, drivers.ErrInvalid
	}
	info, err := os.Stat(spec.Directory)
	if err != nil || !info.IsDir() {
		return nil, drivers.ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	life, cancel := context.WithCancel(context.Background())
	cmd := d.command(life)
	cmd.Dir = spec.Directory
	cmd.Env = drivers.WithoutClaudeSession(cmd.Environ())
	cmd.WaitDelay = 2 * time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, drivers.ErrLaunch
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		cancel()
		return nil, drivers.ErrLaunch
	}
	if err := cmd.Start(); err != nil {
		in.Close()
		out.Close()
		cancel()
		if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
			return nil, drivers.ErrExecutableNotFound
		}
		return nil, drivers.ErrLaunch
	}

	s := &session{
		cmd: cmd, dir: spec.Directory, stdin: in, stdout: out, cancel: cancel, closed: life.Done(),
		events: make(chan drivers.Event, 64), done: make(chan struct{}), sequence: 2,
	}
	s.modelForVerification = d.modelForVerification
	started := make(chan error, 1)
	go s.read(out, d.verificationResult, started)
	startup, stop := context.WithTimeout(ctx, 12*time.Second)
	defer stop()
	select {
	case <-startup.Done():
		s.Close()
		return nil, errors.Join(drivers.ErrProtocol, startup.Err())
	case err := <-started:
		if err != nil {
			s.Close()
			return nil, err
		}
		return s, nil
	}
}

func (s *session) read(stdout io.Reader, verificationResult chan error, started chan<- error) {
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
	if err := s.initialize(scan, verificationResult); err != nil {
		started <- err
		return
	}
	started <- nil

	var response strings.Builder
	permissions := make(map[string][sha256.Size]byte)
	for scan.Scan() {
		var message wireMessage
		if json.Unmarshal(scan.Bytes(), &message) != nil || message.JSONRPC != "2.0" {
			return
		}
		switch {
		case message.Method == "session/request_permission" && validWireID(message.ID):
			key := permissionIDKey(message.ID)
			fingerprint := sha256.Sum256(message.Params)
			if previous, duplicate := permissions[key]; duplicate {
				if previous == fingerprint {
					continue
				}
				// An ID referring to two different requests has no safe answer.
				s.emit(drivers.Event{Type: "turn.failed", Reason: "terminal_required"})
				return
			}
			if len(permissions) >= 4096 {
				s.emit(drivers.Event{Type: "turn.failed", Reason: "terminal_required"})
				return
			}
			permissions[key] = fingerprint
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

func (s *session) initialize(scan *bufio.Scanner, verificationResult chan error) error {
	var init struct {
		Version int `json:"protocolVersion"`
	}
	if !s.handshake(scan, 1, "initialize", map[string]any{"protocolVersion": 1, "clientCapabilities": map[string]any{}}, &init) || init.Version != 1 {
		return drivers.ErrProtocol
	}
	var start struct {
		SessionID string         `json:"sessionId"`
		Options   []configOption `json:"configOptions"`
	}
	if !s.handshake(scan, 2, "session/new", map[string]any{"cwd": s.dir, "mcpServers": []any{}}, &start) ||
		start.SessionID == "" {
		return drivers.ErrSessionPolicy
	}
	s.id = start.SessionID
	if s.modelForVerification != "" {
		err := s.selectVerificationModel(scan, start.Options, s.modelForVerification)
		verificationResult <- err
		if err != nil {
			return drivers.ErrSessionPolicy
		}
	} else if !s.setModel(start.Options) {
		return drivers.ErrSessionPolicy
	}
	return nil
}

func (s *session) handshake(scan *bufio.Scanner, id uint64, method string, params, result any) bool {
	return s.handshakeResult(scan, id, method, params, result) == nil
}

func (s *session) handshakeResult(scan *bufio.Scanner, id uint64, method string, params, result any) error {
	if s.write(map[string]any{"id": id, "method": method, "params": params}) != nil {
		return errors.New("ACP exchange ended before its expected reply")
	}
	for scan.Scan() {
		var message wireMessage
		if json.Unmarshal(scan.Bytes(), &message) != nil || message.JSONRPC != "2.0" {
			return errors.New("ACP exchange ended before its expected reply")
		}
		var answerID uint64
		if message.Method == "" && json.Unmarshal(message.ID, &answerID) == nil && answerID == id {
			if len(message.Error) != 0 {
				var rpc struct {
					Code int `json:"code"`
				}
				if json.Unmarshal(message.Error, &rpc) != nil {
					return errors.New("invalid ACP error reply")
				}
				return fmt.Errorf("ACP %s returned JSON-RPC error code %d", method, rpc.Code)
			}
			return json.Unmarshal(message.Result, result)
		}
		if len(message.ID) > 0 {
			return errors.New("ACP exchange ended before its expected reply")
		}
	}
	return errors.New("ACP exchange ended before its expected reply")
}

type configOption struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Current  string `json:"currentValue"`
}

func (s *session) selectVerificationModel(scan *bufio.Scanner, options []configOption, modelID string) error {
	for _, option := range options {
		if option.Category != "model" || option.ID == "" {
			continue
		}
		if option.Current == modelID {
			return nil
		}
		s.sequence++
		var result struct {
			Options []configOption `json:"configOptions"`
		}
		if err := s.handshakeResult(scan, s.sequence, "session/set_config_option", map[string]any{
			"sessionId": s.id, "configId": option.ID, "value": modelID,
		}, &result); err != nil {
			return err
		}
		for _, changed := range result.Options {
			if changed.ID == option.ID && changed.Current == modelID {
				return nil
			}
		}
		return errors.New("ACP returned a different current model")
	}
	return errors.New("ACP did not expose a model config option")
}

var modelID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}/[A-Za-z0-9][A-Za-z0-9._+/#:-]{0,127}$`)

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
