// Package codex connects a GUI session to the official Codex app server.
package codex

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

// VerifiedVersion is the CLI release with which the mutation protocol was tested.
const VerifiedVersion = "codex-cli 0.171.0-alpha.13.2"

type Driver struct{ binary string }

func New(binary string) Driver { return Driver{binary} }

func (Driver) Agent() model.Agent { return model.AgentCodex }

func (Driver) Capabilities() drivers.Capabilities {
	return drivers.Capabilities{Chat: true, Approvals: true, Diff: true, Usage: true, Quota: true, AuthProvider: "ChatGPT"}
}

func (d Driver) Start(ctx context.Context, spec drivers.SessionSpec) (drivers.Session, error) {
	return d.connect(ctx, spec.Directory, true)
}

func (d Driver) connect(ctx context.Context, directory string, thread bool) (*conversation, error) {
	path, err := exec.LookPath(d.binary)
	if err != nil {
		return nil, drivers.ErrUnavailable
	}
	dir, err := filepath.EvalSymlinks(directory)
	if err != nil || !filepath.IsAbs(dir) {
		return nil, drivers.ErrInvalid
	}
	startup, finish := context.WithTimeout(ctx, 10*time.Second)
	defer finish()
	version := exec.CommandContext(startup, path, "--version")
	version.Dir = dir
	version.Env = subscriptionEnvironment(os.Environ())
	raw, err := version.Output()
	if err != nil || strings.TrimSpace(string(raw)) != VerifiedVersion {
		return nil, drivers.ErrUnavailable
	}

	procCtx, stop := context.WithCancel(ctx)
	proc := exec.CommandContext(procCtx, path, "app-server", "--listen", "stdio://", "--disable", "hooks",
		"--disable", "plugins", "--disable", "shell_tool", "-c", "mcp_servers={}")
	proc.Dir, proc.Env = dir, version.Env
	proc.WaitDelay = 2 * time.Second
	stdin, err := proc.StdinPipe()
	if err != nil {
		stop()
		return nil, drivers.ErrUnavailable
	}
	stdout, err := proc.StdoutPipe()
	if err != nil {
		stdin.Close()
		stop()
		return nil, drivers.ErrUnavailable
	}
	if err := proc.Start(); err != nil {
		stdin.Close()
		stdout.Close()
		stop()
		return nil, drivers.ErrUnavailable
	}
	client := &conversation{
		ctx: procCtx, stop: stop, dir: dir, process: proc, events: make(chan drivers.Event, 128),
		done: make(chan struct{}), send: make(chan any, 16), waiting: make(map[int64]chan rpcMessage),
		changes: make(map[itemKey]fileChange), seen: make(map[itemKey]bool),
	}
	go client.writeTo(stdin)
	go client.readFrom(stdout)
	if err := client.initialize(startup, thread); err != nil {
		_ = client.Close()
		return nil, drivers.ErrUnavailable
	}
	return client, nil
}

func subscriptionEnvironment(env []string) []string {
	var out []string
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "OPENAI_API_KEY", "CODEX_API_KEY", "AZURE_OPENAI_API_KEY", "OPENAI_BASE_URL":
		default:
			out = append(out, entry)
		}
	}
	return out
}

type conversation struct {
	ctx     context.Context
	stop    context.CancelFunc
	dir     string
	process *exec.Cmd
	events  chan drivers.Event
	done    chan struct{}
	send    chan any

	mu        sync.Mutex
	rpcID     int64
	waiting   map[int64]chan rpcMessage
	thread    string
	modelName string
	turn      string
	active    bool
	closing   bool
	changes   map[itemKey]fileChange
	seen      map[itemKey]bool
	pending   *permission
}

type rpcMessage struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
}

func (c *conversation) Events() <-chan drivers.Event { return c.events }

func (c *conversation) Close() error {
	c.stop()
	<-c.done
	return nil
}

func (c *conversation) Interrupt(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closing {
		return drivers.ErrClosed
	}
	c.emit(drivers.Event{Type: "turn.cancelled"})
	c.stop()
	return nil
}

func (c *conversation) emit(event drivers.Event) {
	select {
	case c.events <- event:
	default:
		c.stop()
	}
}

func (c *conversation) queue(value any) error {
	select {
	case <-c.ctx.Done():
		return drivers.ErrClosed
	default:
	}
	select {
	case c.send <- value:
		return nil
	default:
		c.stop()
		return drivers.ErrUnavailable
	}
}

func (c *conversation) request(ctx context.Context, method string, params, result any) error {
	c.mu.Lock()
	c.rpcID++
	id := c.rpcID
	response := make(chan rpcMessage, 1)
	c.waiting[id] = response
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.waiting, id)
		c.mu.Unlock()
	}()
	if err := c.queue(map[string]any{"id": id, "method": method, "params": params}); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.ctx.Done():
		return drivers.ErrClosed
	case reply := <-response:
		if len(reply.Error) != 0 || len(reply.Result) == 0 {
			return drivers.ErrUnavailable
		}
		if result != nil && json.Unmarshal(reply.Result, result) != nil {
			return drivers.ErrUnavailable
		}
		return nil
	}
}

func (c *conversation) initialize(ctx context.Context, thread bool) error {
	params := map[string]any{"clientInfo": map[string]string{"name": "active_stack", "version": "1"}}
	if err := c.request(ctx, "initialize", params, nil); err != nil {
		return err
	}
	if err := c.queue(map[string]string{"method": "initialized"}); err != nil {
		return err
	}
	var account struct {
		Account struct{ Type string } `json:"account"`
	}
	if err := c.request(ctx, "account/read", map[string]bool{"refreshToken": false}, &account); err != nil || account.Account.Type != "chatgpt" {
		return drivers.ErrUnavailable
	}
	if !thread {
		return nil
	}
	var started struct {
		Cwd               string
		Model             string
		ApprovalPolicy    string
		ApprovalsReviewer string
		Sandbox           struct {
			Type          string
			NetworkAccess bool
		}
		Thread struct{ ID string }
	}
	threadOptions := map[string]any{
		"cwd": c.dir, "ephemeral": true, "approvalPolicy": "on-request", "sandbox": "read-only", "approvalsReviewer": "user",
	}
	if err := c.request(ctx, "thread/start", threadOptions, &started); err != nil ||
		started.Cwd != c.dir || started.ApprovalPolicy != "on-request" || started.ApprovalsReviewer != "user" || started.Sandbox.Type != "readOnly" ||
		started.Sandbox.NetworkAccess || started.Thread.ID == "" {
		return drivers.ErrUnavailable
	}
	c.mu.Lock()
	c.thread = started.Thread.ID
	c.modelName = started.Model
	c.mu.Unlock()
	return nil
}

func (c *conversation) writeTo(output io.WriteCloser) {
	defer output.Close()
	encoder := json.NewEncoder(output)
	for {
		select {
		case <-c.ctx.Done():
			return
		case value := <-c.send:
			if encoder.Encode(value) != nil {
				c.stop()
				return
			}
		}
	}
}

func (c *conversation) readFrom(input io.ReadCloser) {
	lines := bufio.NewScanner(input)
	lines.Buffer(make([]byte, 64<<10), 1<<20)
	for lines.Scan() {
		var msg rpcMessage
		if err := json.Unmarshal(lines.Bytes(), &msg); err != nil {
			break
		}
		c.receive(msg)
	}
	_ = input.Close()
	c.mu.Lock()
	c.closing = true
	c.clearPermission()
	if c.ctx.Err() == nil {
		c.emit(drivers.Event{Type: "turn.failed"})
	}
	close(c.events)
	c.mu.Unlock()
	c.stop()
	_ = c.process.Wait()
	close(c.done)
}

var _ drivers.AgentDriver = Driver{}
var _ drivers.Session = (*conversation)(nil)
