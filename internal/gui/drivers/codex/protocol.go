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

type permission struct {
	id      string
	rpcID   json.RawMessage
	key     itemKey
	change  fileChange
	preview drivers.Approval
	timer   *time.Timer
	dynamic bool
}

func (c *conversation) Send(ctx context.Context, msg drivers.Message) error {
	text := strings.TrimSpace(msg.Text)
	if text == "" || strings.HasPrefix(text, "/") || len(text) > 16<<10 {
		return drivers.ErrInvalid
	}
	c.mu.Lock()
	if c.closing || c.ctx.Err() != nil {
		c.mu.Unlock()
		return drivers.ErrClosed
	}
	if c.active {
		c.mu.Unlock()
		return drivers.ErrPending
	}
	c.active = true
	c.turn = ""
	clear(c.changes)
	clear(c.seen)
	thread := c.thread
	effort := c.override
	c.emit(drivers.Event{Type: "user.message", Text: msg.Text})
	c.emit(drivers.Event{Type: "turn.started"})
	c.mu.Unlock()

	params := map[string]any{
		"threadId": thread,
		"input":    []any{map[string]any{"type": "text", "text": msg.Text, "text_elements": []string{}}},
	}
	if effort != "" {
		params["effort"] = effort
	}
	var started struct{ Turn struct{ ID string } }
	if err := c.request(ctx, "turn/start", params, &started); err != nil || started.Turn.ID == "" {
		c.stop()
		return drivers.ErrUnavailable
	}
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
	p := c.pending
	if p == nil || p.id != id {
		return drivers.ErrRequestGone
	}
	if decision == drivers.Allow {
		preview, ok := reviewableChange(c.dir, p.change, p.id)
		if !ok || preview != p.preview {
			_ = c.resolve(drivers.Deny)
			return drivers.ErrRequestGone
		}
		if !p.dynamic || applyMediatedPatch(c.dir, p.change, p.preview) != nil {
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
	if p.dynamic {
		if decision == drivers.Allow {
			return c.toolResult(p.rpcID, true, "The approved diff was applied.")
		}
		return c.toolResult(p.rpcID, false, "The edit was declined or is no longer valid.")
	}
	native := "decline"
	return c.respond(p.rpcID, native)
}

func (c *conversation) invalidate(reason string) {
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
	ThreadID  string
	TurnID    string
	ItemID    string
	CallID    string
	Tool      string
	Arguments json.RawMessage
	Turn      struct {
		ID     string
		Status string
	}
	Item struct {
		ID      string
		Type    string
		Text    string
		Changes []fileChange
	}
	GrantRoot  *string
	TokenUsage struct {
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
		if json.Unmarshal(msg.ID, &id) == nil && c.waiting[id] != nil {
			c.waiting[id] <- msg
			delete(c.waiting, id)
		}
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
	if json.Unmarshal(msg.Params, &n) != nil || !c.active || n.ThreadID != c.thread {
		return
	}
	if msg.Method == "turn/started" && c.turn == "" {
		c.turn = n.Turn.ID
	}
	switch msg.Method {
	case "turn/completed":
		if c.turn != "" && n.Turn.ID == c.turn {
			c.invalidate("turnEnded")
			c.active = false
			switch n.Turn.Status {
			case "completed":
				c.emit(drivers.Event{Type: "turn.completed"})
			case "interrupted":
				c.emit(drivers.Event{Type: "turn.cancelled"})
			default:
				c.emit(drivers.Event{Type: "turn.failed"})
			}
		}
	default:
		if c.turn != "" && n.TurnID == c.turn {
			c.handleNotification(msg.Method, n)
		}
	}
}

func (c *conversation) handleNotification(method string, n notification) {
	key := itemKey{n.ThreadID, n.TurnID, n.Item.ID}
	switch method {
	case "item/started":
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
		delete(c.changes, key)
		if c.pending != nil && c.pending.key == key {
			c.invalidate("closed")
		}
		if n.Item.Type == "agentMessage" && n.Item.Text != "" {
			text := n.Item.Text
			if len(text) > 32<<10 {
				text = strings.ToValidUTF8(text[:32<<10], "") + "…"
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

func (c *conversation) handleRequest(msg rpcMessage, n notification) {
	switch msg.Method {
	case "item/tool/call":
		c.toolCall(msg, n)
	case "item/fileChange/requestApproval":
		// Native file approval can rerun with elevated sandbox permissions.
		if c.runner != nil {
			_ = c.respond(msg.ID, "decline")
			return
		}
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
		if n.GrantRoot != nil || c.pending != nil || !c.active || n.ThreadID != c.thread ||
			n.TurnID != c.turn || c.turn == "" || !ok || c.seen[key] || len(c.seen) >= 64 {
			_ = c.respond(msg.ID, "decline")
			return
		}
		c.seen[key] = true
		if !c.requestPatch(msg.ID, key, change, false) {
			_ = c.respond(msg.ID, "decline")
		}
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

func (c *conversation) requestPatch(rpcID json.RawMessage, key itemKey, change fileChange, dynamic bool) bool {
	c.rpcID++
	id := "codex-" + strconv.FormatInt(c.rpcID, 10)
	preview, ok := reviewableChange(c.dir, change, id)
	if !ok {
		return false
	}
	p := &permission{id: id, rpcID: rpcID, key: key, change: change, preview: preview, dynamic: dynamic}
	p.timer = time.AfterFunc(45*time.Second, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.pending == p {
			c.invalidate("expired")
		}
	})
	c.pending = p
	c.emit(drivers.Event{Type: "approval.requested", Approval: &preview})
	return true
}
