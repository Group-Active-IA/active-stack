package codex

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type itemKey struct{ thread, turn, item string }

// turnState identifies one submission, including the time before Codex
// announces its ID. Its fields are protected by the conversation mutex.
type turnState struct {
	id              string
	ready           chan struct{}
	done            chan struct{}
	interrupting    bool
	subagentsClosed bool
	pendingChildren map[string]*subagentAttempt
	planning        bool
	compaction      bool

	pendingGeneratedImages map[string]struct{}
}

func newTurn() *turnState {
	return &turnState{ready: make(chan struct{}), done: make(chan struct{})}
}

func (t *turnState) identify(id string) {
	if t.id == "" && id != "" {
		t.id = id
		close(t.ready)
	}
}

// approvalTTL is how long a request waits for the person before it is denied.
const approvalTTL = 5 * time.Minute

type permission struct {
	id      string
	rpcID   json.RawMessage
	key     itemKey
	change  fileChange
	preview drivers.Approval
	timer   *time.Timer
}

func (c *conversation) Send(ctx context.Context, msg drivers.Message) error {
	if strings.TrimSpace(msg.Text) == "/plan" && len(msg.Attachments) == 0 && len(msg.Files) == 0 {
		_, err := c.SetPlanningMode(ctx, "plan")
		return err
	}
	call, input, err := c.prepareTurnInput(ctx, msg)
	if err != nil {
		return err
	}
	c.mu.Lock()
	if c.closing || c.ctx.Err() != nil {
		c.mu.Unlock()
		return drivers.ErrClosed
	}
	if c.turn != nil || c.goalChanging {
		c.mu.Unlock()
		return drivers.ErrPending
	}
	turn := newTurn()
	turn.compaction = call.compact
	c.turn = turn
	clear(c.changes)
	clear(c.seen)
	thread := c.thread
	effort, chosen := c.override, c.modelSel
	mode := c.mode
	var collaboration map[string]any
	if !call.compact {
		collaboration = c.collabParams(turn)
	}
	c.emit(drivers.Event{Type: "user.message", Text: shownTurnInput(msg)})
	c.emit(drivers.Event{Type: "turn.started"})
	for _, skill := range call.skills {
		c.emit(drivers.Event{Type: "tool.used", Text: "Skill", Reason: skill.name})
	}
	c.mu.Unlock()

	if call.compact {
		// Compaction is its own request; its turn arrives by notification.
		if err := c.request(ctx, "thread/compact/start", map[string]any{"threadId": thread}, nil); err != nil {
			c.stop()
			return drivers.ErrUnavailable
		}
		return nil
	}
	params := map[string]any{"threadId": thread, "input": input}
	if effort != "" {
		params["effort"] = effort
	}
	if chosen != "" {
		params["model"] = chosen
	}
	if policy, ok := modePolicies[mode]; ok {
		params["approvalPolicy"], params["sandboxPolicy"] = policy.approval, map[string]any{"type": policy.sandbox}
	}
	if collaboration != nil {
		params["collaborationMode"] = collaboration
		if turn.planning {
			params["approvalPolicy"] = "never"
			params["sandboxPolicy"] = map[string]any{"type": "readOnly"}
		} else if mode == "" {
			params["approvalPolicy"] = "on-request"
			params["sandboxPolicy"] = map[string]any{"type": "readOnly"}
		}
	}
	var started struct{ Turn struct{ ID string } }
	if err := c.request(ctx, "turn/start", params, &started); err != nil || started.Turn.ID == "" {
		if !c.rejectUnstartedPlan(turn, err) {
			c.stop()
		}
		return drivers.ErrUnavailable
	}
	c.mu.Lock()
	c.appliedGoalMode, c.appliedGoalPlan = mode, turn.planning
	if c.turn == turn {
		turn.identify(started.Turn.ID)
	}
	c.mu.Unlock()
	return nil
}

func (c *conversation) Decide(ctx context.Context, id string, decision drivers.Decision) error {
	if decision != drivers.Allow && decision != drivers.Deny {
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
	if q := c.question; q != nil && q.id == id {
		// A question is answered, never allowed; refusing sends no answers.
		if decision != drivers.Deny {
			return drivers.ErrInvalid
		}
		return c.reply(nil)
	}
	p := c.pending
	if p == nil || p.id != id {
		return drivers.ErrRequestGone
	}
	if decision == drivers.Allow {
		preview, ok := reviewableChange(c.dir, p.change, p.id)
		if !ok || !sameFileApproval(preview, p.preview) {
			_ = c.resolve(drivers.Deny)
			return drivers.ErrRequestGone
		}
	}
	return c.resolve(decision)
}

func (c *conversation) clearPermission() {
	if c.pending != nil {
		c.pending.timer.Stop()
		c.pending = nil
	}
}

func (c *conversation) resolve(decision drivers.Decision) error {
	p := c.pending
	c.clearPermission()
	native := "decline"
	if decision == drivers.Allow {
		native = "accept"
	}
	return c.respond(p.rpcID, native)
}

func (c *conversation) invalidate(reason string) {
	if q := c.question; q != nil && (reason == "turnEnded" || reason == "interrupted") {
		_ = c.reply(nil)
		c.emit(drivers.Event{Type: "approval.resolved", RequestID: q.id, Decision: drivers.Deny, Reason: reason})
	}
	if c.pending == nil {
		return
	}
	id := c.pending.id
	_ = c.resolve(drivers.Deny)
	c.emit(drivers.Event{Type: "approval.resolved", RequestID: id, Decision: drivers.Deny, Reason: reason})
}

func (c *conversation) respond(id json.RawMessage, decision string) error {
	return c.queue(map[string]any{"id": id, "result": map[string]string{"decision": decision}})
}

type notification struct {
	ThreadID string
	TurnID   string
	ItemID   string
	Turn     struct {
		ID     string
		Status string
	}
	Item struct {
		ID            string
		Type          string
		Text          string
		Changes       []fileChange
		Server        string
		Tool          string
		EnvironmentID string
		Path          string
		Status        string
		SearchAction  json.RawMessage   `json:"action"`
		SearchResults []json.RawMessage `json:"results"`
		ExitCode      *int32
		SubagentKind  string `json:"kind"`
		AgentThreadID string
		collaborationItem
		Result            json.RawMessage
		FileID            *string
		ContentItems      []artifactContent
		MCPAppUI          *struct{} `json:"mcpAppUi"`
		MCPAppResourceURI string    `json:"mcpAppResourceUri"`
	}
	GrantRoot   *string
	Plan        []nativePlanStep
	Explanation string
	Delta       string
	TokenUsage  struct {
		Total struct {
			InputTokens           *int64
			OutputTokens          *int64
			CachedInputTokens     *int64
			CacheWriteInputTokens *int64
		}
	}
}

func (c *conversation) receive(msg rpcMessage) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if msg.Method == "" {
		var id int64
		if json.Unmarshal(msg.ID, &id) == nil {
			if pending, ok := c.waiting[id]; ok {
				pending.reply <- msg
				delete(c.waiting, id)
			}
		}
		return
	}
	if len(msg.ID) == 0 && msg.Method == mcpStartupStatusMethod {
		c.observeMCPStartup(msg.Params)
		return
	}
	if len(msg.ID) == 0 && c.receiveGoal(msg) {
		return
	}
	var n notification
	if len(msg.ID) != 0 {
		if json.Unmarshal(msg.Params, &n) != nil {
			c.stop()
			return
		}
		c.handleRequest(msg, n)
		return
	}
	turn := c.turn
	if json.Unmarshal(msg.Params, &n) != nil {
		return
	}
	if n.ThreadID != c.thread {
		c.receiveChild(msg.Method, n)
		return
	}
	if turn == nil && msg.Method == "turn/started" && n.Turn.ID != "" && c.goalLocksPermission() {
		turn = newTurn()
		c.turn = turn
		clear(c.changes)
		clear(c.seen)
		c.emit(drivers.Event{Type: "turn.started"})
	}
	if turn == nil {
		return
	}
	switch msg.Method {
	case "turn/started":
		turn.identify(n.Turn.ID)
	case "turn/completed":
		if turn.id != "" && n.Turn.ID == turn.id {
			c.invalidate("turnEnded")
			c.finishGeneratedImages(turn)
			c.turn = nil
			turn.pendingChildren = nil
			switch n.Turn.Status {
			case "completed":
				c.finishPlan(turn, "completed")
				c.emit(drivers.Event{Type: "turn.completed"})
			case "interrupted":
				c.endSubagents(turn, "detached")
				c.finishPlan(turn, "cancelled")
				c.emit(drivers.Event{Type: "turn.cancelled"})
			default:
				c.endSubagents(turn, "detached")
				c.finishPlan(turn, "failed")
				c.emit(drivers.Event{Type: "turn.failed"})
			}
			close(turn.done)
		}
	default:
		if turn.id != "" && n.TurnID == turn.id {
			c.applyPlanNotification(msg.Method, n)
			c.handleNotification(msg.Method, n)
		}
	}
}

func (c *conversation) handleNotification(method string, n notification) {
	key := itemKey{n.ThreadID, n.TurnID, n.Item.ID}
	if method == "item/started" || method == "item/completed" {
		switch n.Item.Type {
		case "collabAgentToolCall":
			c.receiveCollaboration(n)
		case "subAgentActivity":
			c.receiveSubagentActivity(n)
		}
	}
	switch method {
	case "item/started":
		if n.Item.Type == "mcpToolCall" {
			c.observeMCPTool(n)
		}
		if tool, target, ok := toolUsed(n); ok {
			id := commandEventID(n)
			if id == "" {
				id = artifactToolID(n)
				if id == "" {
					id = webToolID(n)
				}
			}
			if n.Item.Type == "imageGeneration" && id != "" {
				if c.turn.pendingGeneratedImages == nil {
					c.turn.pendingGeneratedImages = make(map[string]struct{})
				}
				c.turn.pendingGeneratedImages[id] = struct{}{}
			}
			c.emit(drivers.Event{Type: "tool.used", ID: id, Text: tool, Reason: target})
		}
		if n.Item.Type != "fileChange" || n.Item.ID == "" || len(c.changes) >= 64 || len(c.seen) >= 64 {
			return
		}
		if _, duplicate := c.changes[key]; duplicate || len(n.Item.Changes) != 1 {
			delete(c.changes, key)
			c.seen[key] = true
			if c.pending != nil && c.pending.key == key {
				c.invalidate("duplicate")
			}
			return
		}
		c.changes[key] = n.Item.Changes[0]
	case "item/fileChange/patchUpdated":
		key.item = n.ItemID
		if _, tracked := c.changes[key]; tracked {
			delete(c.changes, key)
			c.seen[key] = true
		}
		if c.pending != nil && c.pending.key == key {
			c.invalidate("changed")
		}
	case "item/completed":
		if event, ok := commandResult(n); ok {
			c.emit(event)
		}
		c.publishArtifacts(n)
		c.publishWebToolResult(n)
		delete(c.changes, key)
		if c.pending != nil && c.pending.key == key {
			c.invalidate("closed")
		}
		if n.Item.Type == "agentMessage" && n.Item.Text != "" {
			text := n.Item.Text
			if len(text) > maxReply {
				text = strings.ToValidUTF8(text[:maxReply], "") + "…"
			}
			c.emit(drivers.Event{Type: "assistant.completed", Text: text})
		}
	case "thread/tokenUsage/updated":
		total := n.TokenUsage.Total
		c.emit(drivers.Event{Type: "usage.reported", Usage: &drivers.Usage{
			InputTokens: total.InputTokens, OutputTokens: total.OutputTokens,
			CachedInputTokens: total.CachedInputTokens, CacheWriteInputTokens: total.CacheWriteInputTokens,
			Model: c.modelName, Cumulative: true, Subscription: true,
		}})
	}
}

// declineUnseen refuses an edit the person never saw and leaves a notice in the chat.
func (c *conversation) declineUnseen(id json.RawMessage, change fileChange) {
	_ = c.respond(id, "decline")
	path, ok := relativeChangePath(c.dir, change.Path)
	if !ok {
		path = ""
	}
	c.emit(drivers.Event{Type: drivers.EditDeclined, Detail: drivers.ShownPath(path)})
}

func (c *conversation) handleRequest(msg rpcMessage, n notification) {
	switch msg.Method {
	case "item/fileChange/requestApproval":
		key := itemKey{n.ThreadID, n.TurnID, n.ItemID}
		if c.pending != nil && c.pending.key == key {
			sameRPC := string(c.pending.rpcID) == string(msg.ID)
			c.invalidate("duplicate")
			if !sameRPC {
				_ = c.respond(msg.ID, "decline")
			}
			return
		}
		change, ok := c.changes[key]
		if n.GrantRoot != nil || c.pending != nil || c.turn == nil || c.turn.planning || c.turn.interrupting || n.ThreadID != c.thread ||
			n.TurnID != c.turn.id || c.turn.id == "" || !ok || c.seen[key] || len(c.seen) >= 64 {
			if ok && c.seen[key] {
				// A repeat: the person already saw this edit or its notice.
				_ = c.respond(msg.ID, "decline")
				return
			}
			c.declineUnseen(msg.ID, change)
			return
		}
		c.seen[key] = true
		c.rpcID++
		id := "codex-" + strconv.FormatInt(c.rpcID, 10)
		preview, ok := reviewableChange(c.dir, change, id)
		if !ok {
			c.declineUnseen(msg.ID, change)
			return
		}
		preview.Deadline = time.Now().Add(approvalTTL)
		p := &permission{id: id, rpcID: msg.ID, key: key, change: change, preview: preview}
		p.timer = time.AfterFunc(approvalTTL, func() {
			c.mu.Lock()
			defer c.mu.Unlock()
			if c.pending == p {
				c.invalidate("expired")
			}
		})
		c.pending = p
		c.emit(drivers.Event{Type: "approval.requested", Approval: &preview})
	case "item/tool/requestUserInput":
		c.askPerson(msg, n)
	case "item/commandExecution/requestApproval":
		_ = c.respond(msg.ID, "decline")
	case "item/permissions/requestApproval":
		_ = c.queue(map[string]any{"id": msg.ID, "result": map[string]any{
			"permissions": map[string]any{}, "scope": "turn",
		}})
	default:
		_ = c.queue(map[string]any{"id": msg.ID, "error": map[string]any{"code": -32601, "message": "Unsupported request"}})
	}
}

// maxReply is the largest agent reply kept whole; a longer one is cut with an ellipsis.
const maxReply = 256 << 10

// sameFileApproval compares the parts of a file approval the person reviewed.
func sameFileApproval(a, b drivers.Approval) bool {
	return a.ID == b.ID && a.Operation == b.Operation && a.Tool == b.Tool && a.Path == b.Path && a.Before == b.Before && a.After == b.After
}
