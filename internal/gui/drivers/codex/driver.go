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

type Driver struct {
	binary     string
	openRunner func(context.Context, context.Context, string, string) (*conversation, error)
}

func New(binary string) Driver { return Driver{binary: binary, openRunner: sandboxRunner} }

func (Driver) Agent() model.Agent { return model.AgentCodex }

func (Driver) Capabilities() drivers.Capabilities {
	return drivers.Capabilities{Chat: true, Approvals: true, Diff: true, Usage: true, Quota: true, Effort: true, AuthProvider: "ChatGPT"}
}

func (d Driver) Start(ctx context.Context, spec drivers.SessionSpec) (drivers.Session, error) {
	return d.StartWithSelection(ctx, spec, drivers.ModelSelection{})
}

func (d Driver) StartWithSelection(ctx context.Context, spec drivers.SessionSpec, selection drivers.ModelSelection) (drivers.Session, error) {
	if !selection.Valid() {
		return nil, drivers.ErrInvalid
	}
	session, err := d.connect(ctx, spec.Directory, &selection, sessionPolicy(spec))
	if err != nil {
		return nil, err
	}
	return session, nil
}

func (d Driver) connect(ctx context.Context, directory string, selection *drivers.ModelSelection, policy chatPolicy) (*conversation, error) {
	path, err := exec.LookPath(d.binary)
	if err != nil {
		return nil, drivers.ErrExecutableNotFound
	}
	dir, err := filepath.EvalSymlinks(directory)
	if err != nil || !filepath.IsAbs(dir) {
		return nil, drivers.ErrInvalid
	}
	startup, finish := context.WithTimeout(ctx, 20*time.Second)
	defer finish()
	args := []string{"app-server", "--listen", "stdio://", "--disable", "hooks",
		"--disable", "plugins", "--disable", "shell_tool", "-c", "mcp_servers={}"}
	if selection != nil {
		args = append(args, "--enable", "code_mode", "--enable", "code_mode_host", "--enable", "code_mode_only",
			"--disable", "multi_agent", "--disable", "multi_agent_v2", "--disable", "apps", "-c", "web_search=\"disabled\"")
	}
	client, err := startProcess(ctx, path, dir, subscriptionEnvironment(os.Environ()), args, nil)
	if err != nil {
		return nil, err
	}
	client.policy = policy
	if err := client.initialize(startup, selection); err != nil {
		_ = client.Close()
		return nil, err
	}
	if selection != nil {
		runner, err := d.openRunner(client.ctx, startup, path, dir)
		if err != nil {
			_ = client.Close()
			return nil, err
		}
		client.mu.Lock()
		client.runner = runner
		client.mu.Unlock()
		if err := client.verifyRunner(startup); err != nil {
			_ = client.Close()
			return nil, err
		}
	}
	return client, nil
}

func startProcess(ctx context.Context, path, dir string, env, args []string, clean func()) (*conversation, error) {
	procCtx, stop := context.WithCancel(ctx)
	proc := exec.CommandContext(procCtx, path, args...)
	proc.Dir, proc.Env = dir, env
	proc.WaitDelay = 2 * time.Second
	stdin, err := proc.StdinPipe()
	if err != nil {
		stop()
		return nil, drivers.ErrLaunch
	}
	stdout, err := proc.StdoutPipe()
	if err != nil {
		stdin.Close()
		stop()
		return nil, drivers.ErrLaunch
	}
	if err := proc.Start(); err != nil {
		stdin.Close()
		stdout.Close()
		stop()
		return nil, drivers.ErrLaunch
	}
	client := &conversation{
		ctx: procCtx, stop: stop, dir: dir, process: proc, events: make(chan drivers.Event, 128), clean: clean,
		done: make(chan struct{}), send: make(chan any, 16), waiting: make(map[int64]chan rpcMessage),
		changes: make(map[itemKey]fileChange), seen: make(map[itemKey]bool),
	}
	go client.writeTo(stdin)
	go client.readFrom(stdout)
	return client, nil
}

func subscriptionEnvironment(env []string) []string {
	var out []string
	for _, entry := range drivers.WithoutClaudeSession(env) {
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
	provider  string
	effort    string
	override  string
	turn      string
	active    bool
	closing   bool
	changes   map[itemKey]fileChange
	seen      map[itemKey]bool
	pending   *permission
	policy    chatPolicy
	runner    *conversation
	command   bool
	clean     func()
}

type rpcMessage struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
}

func (c *conversation) Events() <-chan drivers.Event { return c.events }

func (c *conversation) Details() drivers.SessionDetails {
	c.mu.Lock()
	defer c.mu.Unlock()
	return drivers.SessionDetails{Provider: c.provider, Model: c.modelName, Effort: c.effort,
		PermissionTier: c.policy.tier, PermissionFallback: c.policy.fallback, BroadPermissions: c.policy.writable()}
}

func (c *conversation) Close() error {
	c.stop()
	<-c.done
	if c.runner != nil {
		_ = c.runner.Close()
	}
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

func (c *conversation) handshake(ctx context.Context, tools bool) error {
	params := map[string]any{"clientInfo": map[string]string{"name": "active_stack", "version": "1"}}
	if tools {
		params["capabilities"] = map[string]bool{"experimentalApi": true}
	}
	var initialized struct{ UserAgent string }
	if err := c.request(ctx, "initialize", params, &initialized); err != nil || initialized.UserAgent == "" {
		return drivers.ErrProtocol
	}
	if tools {
		product, _, _ := strings.Cut(initialized.UserAgent, " (")
		if !strings.HasSuffix(product, "/0.173.0") {
			return drivers.ErrSessionPolicy
		}
	}
	if err := c.queue(map[string]string{"method": "initialized"}); err != nil {
		return drivers.ErrProtocol
	}
	return nil
}

func (c *conversation) initialize(ctx context.Context, selection *drivers.ModelSelection) error {
	if err := c.handshake(ctx, selection != nil); err != nil {
		return err
	}
	var account struct {
		Account struct{ Type string } `json:"account"`
	}
	if err := c.request(ctx, "account/read", map[string]bool{"refreshToken": false}, &account); err != nil {
		return drivers.ErrProtocol
	}
	if account.Account.Type != "chatgpt" {
		return drivers.ErrSubscription
	}
	if selection == nil {
		return nil
	}
	var started struct {
		Cwd               string
		Model             string
		ModelProvider     string
		ReasoningEffort   string
		ApprovalPolicy    string
		ApprovalsReviewer string
		Sandbox           struct {
			Type          string
			NetworkAccess bool
		}
		Thread struct {
			ID           string
			Environments []json.RawMessage
		}
	}
	sandbox, sandboxType := "read-only", "readOnly"
	if c.policy.writable() {
		sandbox, sandboxType = "workspace-write", "workspaceWrite"
	}
	threadOptions := map[string]any{
		"cwd": c.dir, "ephemeral": true, "approvalPolicy": c.policy.approval(), "sandbox": sandbox, "approvalsReviewer": "user",
		"environments": []any{}, "dynamicTools": c.policy.dynamicTools(),
		"developerInstructions": c.policy.toolInstructions(),
	}
	if selection.Model != "" {
		threadOptions["model"] = selection.Model
	}
	if selection.Effort != "" {
		threadOptions["config"] = map[string]string{"model_reasoning_effort": selection.Effort}
	}
	if err := c.request(ctx, "thread/start", threadOptions, &started); err != nil ||
		started.Cwd != c.dir || started.ApprovalPolicy != c.policy.approval() || started.ApprovalsReviewer != "user" || started.Sandbox.Type != sandboxType ||
		started.Sandbox.NetworkAccess || started.Thread.ID == "" ||
		started.Thread.Environments == nil || len(started.Thread.Environments) != 0 {
		return drivers.ErrSessionPolicy
	}
	c.mu.Lock()
	c.thread = started.Thread.ID
	c.modelName, c.provider, c.override = started.Model, started.ModelProvider, selection.Effort
	if selection.Effort == "" || selection.Effort == started.ReasoningEffort {
		c.effort = started.ReasoningEffort
	}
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
	if c.clean != nil {
		c.clean()
	}
	close(c.done)
}

var _ drivers.AgentDriver = Driver{}
var _ drivers.ModelCatalogDriver = Driver{}
var _ drivers.DescribedSession = (*conversation)(nil)
var _ drivers.Session = (*conversation)(nil)
