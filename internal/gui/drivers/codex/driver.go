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

type Driver struct{ binary string }

func New(binary string) Driver { return Driver{binary} }

func (Driver) Agent() model.Agent { return model.AgentCodex }

func (Driver) Capabilities() drivers.Capabilities {
	return drivers.Capabilities{Chat: true, Approvals: true, Diff: true, Usage: true, Quota: true, Effort: true, Subagents: true, Resume: true, AuthProvider: "ChatGPT", PermissionModes: PermissionModes(), Attachments: imageTypes, PDFText: true}
}

func (d Driver) Start(ctx context.Context, spec drivers.SessionSpec) (drivers.Session, error) {
	return d.StartWithSelection(ctx, spec, drivers.ModelSelection{})
}

func (d Driver) StartWithSelection(ctx context.Context, spec drivers.SessionSpec, selection drivers.ModelSelection) (drivers.Session, error) {
	if !selection.Valid() {
		return nil, drivers.ErrInvalid
	}
	if spec.SessionID != "" && !savedThreadIDPattern.MatchString(spec.SessionID) {
		return nil, drivers.ErrSavedThreadNotFound
	}
	if (spec.Persist || spec.SessionID != "") && spec.ProjectID == "" {
		return nil, drivers.ErrInvalid
	}
	session, err := d.connect(ctx, spec.Directory, spec.SessionID != "")
	if err != nil {
		return nil, err
	}
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := session.startThread(startup, spec, selection); err != nil {
		_ = session.Close()
		return nil, err
	}
	session.loadPlanning(spec.SessionID != "")
	if session.savedID != "" {
		go session.loadGoal()
	}
	go session.loadSkills()
	return session, nil
}

func (d Driver) connect(ctx context.Context, directory string, requireCanonical bool) (*conversation, error) {
	path, err := exec.LookPath(d.binary)
	if err != nil {
		return nil, drivers.ErrExecutableNotFound
	}
	dir, err := filepath.EvalSymlinks(directory)
	if err != nil || !filepath.IsAbs(dir) {
		return nil, drivers.ErrInvalid
	}
	if requireCanonical && dir != directory {
		return nil, drivers.ErrSavedThreadNotFound
	}
	return startConnection(ctx, path, dir, subscriptionEnvironment(os.Environ()), true)
}

func startConnection(ctx context.Context, path, dir string, env []string, requireAccount bool) (*conversation, error) {
	startup, finish := context.WithTimeout(ctx, 10*time.Second)
	defer finish()
	procCtx, stop := context.WithCancel(ctx)
	proc := exec.CommandContext(procCtx, path, "app-server", "--listen", "stdio://", "--disable", "hooks",
		"--disable", "plugins", "--disable", "shell_tool", "-c", "mcp_servers={}")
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
		ctx: procCtx, stop: stop, dir: dir, process: proc, events: make(chan drivers.Event, 128),
		done: make(chan struct{}), send: make(chan any, 16), waiting: make(map[int64]pendingRPC),
		changes: make(map[itemKey]fileChange), seen: make(map[itemKey]bool),
		skillsReady: make(chan struct{}),
	}
	go client.writeTo(stdin)
	go client.readFrom(stdout)
	if err := client.initialize(startup, requireAccount); err != nil {
		_ = client.Close()
		return nil, err
	}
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
	waiting   map[int64]pendingRPC
	thread    string
	modelName string
	provider  string
	effort    string
	override  string
	modelSel  string
	mode      string
	turn      *turnState
	closing   bool
	changes   map[itemKey]fileChange
	seen      map[itemKey]bool
	pending   *permission
	question  *question
	subagents subagentTracker
	mcp       mcpObservations
	media     drivers.ImageStore

	planning      *drivers.PlanningState
	planItem      string
	resetPlanMode bool

	appliedGoalMode string
	appliedGoalPlan bool
	goalState       drivers.ThreadGoalState
	goalChanging    bool

	// These fields are set at startup, before the caller receives the session.
	savedID     string
	savedSource string
	history     []drivers.Event
	// skills maps each enabled skill to the file Codex reported for it.
	skills      map[string]string
	skillsReady chan struct{}
}

type rpcMessage struct {
	ID               json.RawMessage `json:"id"`
	Method           string          `json:"method"`
	Params           json.RawMessage `json:"params"`
	Result           json.RawMessage `json:"result"`
	Error            json.RawMessage `json:"error"`
	oversizedHistory bool
}

type pendingRPC struct {
	reply   chan rpcMessage
	history bool
}

// Keep Codex's error details private. They can include local paths and text.
type rpcFailure struct {
	Code    int
	Message string
}

func (*rpcFailure) Error() string { return drivers.ErrUnavailable.Error() }
func (*rpcFailure) Unwrap() error { return drivers.ErrUnavailable }

func (c *conversation) Events() <-chan drivers.Event { return c.events }

func (c *conversation) Details() drivers.SessionDetails {
	c.mu.Lock()
	defer c.mu.Unlock()
	return drivers.SessionDetails{Provider: c.provider, Model: c.modelName, Effort: c.effort}
}

// Configure changes the model or effort for the following turns of the open
// thread. The manager has already checked the pair against the live catalog.
func (c *conversation) Configure(ctx context.Context, selection drivers.ModelSelection) error {
	if !selection.Valid() || (selection.Model == "" && selection.Effort == "") {
		return drivers.ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closing || c.ctx.Err() != nil {
		return drivers.ErrClosed
	}
	if c.turn != nil {
		return drivers.ErrPending
	}
	if selection.Model != "" {
		c.modelSel, c.modelName = selection.Model, selection.Model
	}
	if selection.Effort != "" {
		c.override, c.effort = selection.Effort, selection.Effort
	}
	return nil
}

var _ drivers.ConfigurableSession = (*conversation)(nil)

func (c *conversation) Close() error {
	c.stop()
	<-c.done
	return nil
}

func (c *conversation) Interrupt(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	c.mu.Lock()
	if c.closing || c.ctx.Err() != nil {
		c.mu.Unlock()
		return drivers.ErrClosed
	}
	turn := c.turn
	c.mu.Unlock()
	if turn == nil {
		return nil
	}

	// The GUI can show the stop control before Codex assigns the turn ID.
	select {
	case <-turn.ready:
	case <-turn.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-c.ctx.Done():
		return drivers.ErrClosed
	}

	c.mu.Lock()
	if c.turn != turn {
		c.mu.Unlock()
		return nil
	}
	if c.closing || c.ctx.Err() != nil {
		c.mu.Unlock()
		return drivers.ErrClosed
	}
	if err := ctx.Err(); err != nil {
		c.mu.Unlock()
		return err
	}
	send := !turn.interrupting
	turn.interrupting = true
	params := map[string]string{"threadId": c.thread, "turnId": turn.id}
	c.invalidate("interrupted")
	c.mu.Unlock()

	if send {
		defer func() {
			c.mu.Lock()
			turn.interrupting = false
			c.mu.Unlock()
		}()
		if err := c.request(ctx, "turn/interrupt", params, nil); err != nil {
			select {
			case <-turn.done:
				return nil
			default:
				return err
			}
		}
	}

	// The acknowledgement only means the server received the request.
	select {
	case <-turn.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-c.ctx.Done():
		return drivers.ErrClosed
	}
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
	c.waiting[id] = pendingRPC{reply: response, history: method == historyItemsMethod}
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
		if reply.oversizedHistory {
			return errOversizedHistory
		}
		if len(reply.Error) != 0 {
			if method == memoryStatusMethod && memoryStatusUnsupported(reply.Error) {
				return drivers.ErrUnsupported
			}
			var failure rpcFailure
			if json.Unmarshal(reply.Error, &failure) == nil {
				return &failure
			}
			return drivers.ErrUnavailable
		}
		if len(reply.Result) == 0 {
			return drivers.ErrUnavailable
		}
		if result != nil && json.Unmarshal(reply.Result, result) != nil {
			return drivers.ErrUnavailable
		}
		return nil
	}
}

func (c *conversation) initialize(ctx context.Context, requireAccount bool) error {
	// experimentalApi is what lets the app server send the person a question.
	params := map[string]any{"clientInfo": map[string]string{"name": "active_stack", "version": "1"},
		"capabilities": map[string]any{"experimentalApi": true}}
	var initialized map[string]json.RawMessage
	if err := c.request(ctx, "initialize", params, &initialized); err != nil || initialized == nil {
		return drivers.ErrProtocol
	}
	if err := c.queue(map[string]string{"method": "initialized"}); err != nil {
		return drivers.ErrProtocol
	}
	if !requireAccount {
		return nil
	}
	return c.requireChatGPTAccount(ctx)
}

func (c *conversation) requireChatGPTAccount(ctx context.Context) error {
	var account struct {
		Account struct{ Type string } `json:"account"`
	}
	if err := c.request(ctx, "account/read", map[string]bool{"refreshToken": false}, &account); err != nil {
		return drivers.ErrProtocol
	}
	if account.Account.Type != "chatgpt" {
		return drivers.ErrSubscription
	}
	return nil
}

func (c *conversation) startThread(ctx context.Context, spec drivers.SessionSpec, selection drivers.ModelSelection) error {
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
		Thread nativeSavedThread
	}
	persist := spec.Persist || spec.SessionID != ""
	if persist {
		c.savedSource = projectSavedSource(spec.ProjectID)
	}
	threadOptions := map[string]any{
		"cwd": c.dir, "approvalPolicy": "on-request", "sandbox": "read-only", "approvalsReviewer": "user",
	}
	if selection.Model != "" {
		threadOptions["model"] = selection.Model
	}
	if selection.Effort != "" {
		threadOptions["config"] = map[string]string{"model_reasoning_effort": selection.Effort}
	}
	method := "thread/start"
	if spec.SessionID != "" {
		saved, err := c.Get(ctx, spec.SessionID)
		if err != nil {
			return err
		}
		source := c.dir
		if spec.ResumeSource != "" {
			source = spec.ResumeSource
		}
		if saved.Directory != source || !unchangedDirectory(source) || !unchangedDirectory(c.dir) {
			return drivers.ErrSavedThreadNotFound
		}
		// A saved active goal can start a turn as soon as Codex resumes its thread.
		c.mu.Lock()
		c.thread = spec.SessionID
		c.setGoalState("checking", nil)
		c.mu.Unlock()
		method = "thread/resume"
		threadOptions["threadId"] = spec.SessionID
		threadOptions["excludeTurns"] = true
	} else {
		threadOptions["ephemeral"] = !persist
		if persist {
			threadOptions["threadSource"] = c.savedSource
		}
	}
	if err := c.request(ctx, method, threadOptions, &started); err != nil ||
		started.Cwd != c.dir || started.ApprovalPolicy != "on-request" || started.ApprovalsReviewer != "user" || started.Sandbox.Type != "readOnly" ||
		started.Sandbox.NetworkAccess || started.Thread.ID == "" {
		return drivers.ErrSessionPolicy
	}
	if persist {
		if !started.Thread.isSaved(c.savedSource) || started.Thread.Cwd != c.dir || !unchangedDirectory(c.dir) ||
			(spec.SessionID != "" && started.Thread.ID != spec.SessionID) {
			return drivers.ErrSessionPolicy
		}
		if spec.SessionID != "" {
			history, err := c.recentHistory(ctx, started.Thread.ID)
			if c.ctx.Err() != nil {
				return drivers.ErrClosed
			}
			c.history = history
			if err != nil {
				c.emit(drivers.Event{Type: "protocol.warning", Text: "saved_history_incomplete"})
			}
		}
		c.savedID = started.Thread.ID
	} else if started.Thread.Ephemeral != nil && !*started.Thread.Ephemeral {
		return drivers.ErrSessionPolicy
	}
	c.mu.Lock()
	c.thread = started.Thread.ID
	if persist && c.goalState.Availability == "" {
		c.setGoalState("checking", nil)
	}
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

// Codex can echo every image in a userMessage notification. Reserve space
// for the encoded attachment budget, per-image padding and the normal envelope.
const maxWireWithImages = drivers.MaxWireLine + ((drivers.MaxAttachmentBytes+2)/3+drivers.MaxAttachments)*4

// A completed native generation can carry one base64 image plus the envelope.
const maxWireWithGeneratedImage = drivers.MaxWireLine + (maxGeneratedImage+2)/3*4

func largeWireItem(msg rpcMessage) string {
	if len(msg.ID) != 0 || (msg.Method != "item/started" && msg.Method != "item/completed") {
		return ""
	}
	var params struct {
		Item struct{ Type string }
	}
	if json.Unmarshal(msg.Params, &params) != nil {
		return ""
	}
	return params.Item.Type
}

func (c *conversation) receiveWireLine(line []byte, tooLong bool) {
	if tooLong && c.reportOversizedHistory(line) {
		return
	}
	if len(line) == 0 && !tooLong {
		return
	}
	var msg rpcMessage
	if !tooLong && json.Unmarshal(line, &msg) == nil {
		if len(line) <= drivers.MaxWireLine || (len(line) <= maxHistoryWireLine && c.expectsLargeHistoryReply(msg)) {
			c.receive(msg)
			return
		}
		switch largeWireItem(msg) {
		case "userMessage":
			// The chat already shows the message before the server echoes it.
			if len(line) <= maxWireWithImages {
				return
			}
		case "imageGeneration":
			if msg.Method == "item/completed" && len(line) <= maxWireWithGeneratedImage {
				c.receive(msg)
				return
			}
		}
	}
	// Skip stray or oversized output and keep reading the stream.
	c.mu.Lock()
	c.emit(drivers.Event{Type: "protocol.warning"})
	c.mu.Unlock()
}

func (c *conversation) readFrom(input io.ReadCloser) {
	reader := bufio.NewReaderSize(input, 64<<10)
	for {
		line, tooLong, err := readCodexWireLine(reader)
		c.receiveWireLine(line, tooLong)
		if err != nil {
			break
		}
	}
	_ = input.Close()
	c.mu.Lock()
	c.closing = true
	c.clearPermission()
	c.clearQuestion()
	c.endSubagents(nil, "unavailable")
	if c.ctx.Err() == nil {
		c.finishGeneratedImages(c.turn)
		c.emit(drivers.Event{Type: "turn.failed"})
		c.emit(drivers.Event{Type: "session.failed", Text: "process_exited_or_unreadable"})
	}
	close(c.events)
	c.mu.Unlock()
	c.stop()
	_ = c.process.Wait()
	close(c.done)
}

var _ drivers.AgentDriver = Driver{}
var _ drivers.ModelCatalogDriver = Driver{}
var _ drivers.DescribedSession = (*conversation)(nil)
var _ drivers.Session = (*conversation)(nil)
