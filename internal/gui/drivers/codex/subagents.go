package codex

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// Only the chat's latest attempts and the final messages of each attempt are
// retained. Child validation runs outside the notification reader.
const (
	maxAgentAttempts = 16
	maxAgentReaders  = 8
	maxChildMessages = 4
)

type collaborationItem struct {
	Status          string                        `json:"status"`
	SenderThreadID  string                        `json:"senderThreadId"`
	ReceiverThreads []string                      `json:"receiverThreadIds"`
	AgentsStates    map[string]collaborationState `json:"agentsStates"`
}

type collaborationState struct {
	Status string
}

type subagentTracker struct {
	attempts        []*subagentAttempt
	sequence        int
	readers         int
	requiresBinding bool
}

type subagentAttempt struct {
	owner                  *turnState
	number                 int
	call                   string
	childThread, childTurn string
	task, name             string
	status, lastItem       string
	messages               []string
	// reported admits parent tool metadata to the list. verified also
	// admits live messages of the child after a successful metadata read.
	reported, verified, childDone bool
}

func (a *subagentAttempt) active() bool {
	return a.status == "pending" || a.status == "running"
}

func (c *conversation) newSubagent(owner *turnState) *subagentAttempt {
	s := &c.subagents
	if len(s.attempts) == maxAgentAttempts {
		// Prefer to discard the oldest completed attempt.
		i := slices.IndexFunc(s.attempts, func(a *subagentAttempt) bool { return !a.active() })
		if i == -1 {
			i = 0
		}
		s.attempts = slices.Delete(s.attempts, i, i+1)
	}
	s.sequence++
	a := &subagentAttempt{owner: owner, number: s.sequence, status: "pending"}
	s.attempts = append(s.attempts, a)
	return a
}

func (c *conversation) publishSubagents() {
	jobs := make([]drivers.Job, 0, len(c.subagents.attempts))
	for _, a := range c.subagents.attempts {
		if !a.reported && !a.verified {
			continue
		}
		details := &drivers.SubagentJob{Attempt: a.number, Name: a.name, Status: a.status, Openable: a.verified}
		if a.verified {
			details.Transcript = slices.Clone(a.messages)
		}
		jobs = append(jobs, drivers.Job{ID: fmt.Sprintf("codex-agent-%d", a.number), Kind: "agent", Description: a.task, Subagent: details})
	}
	c.emit(drivers.Event{Type: "background.updated", Jobs: jobs})
}

// receiveCollaboration handles the tool-item form of the protocol. A receiver
// string from the item is useful for correlation, but cannot authorize reads
// of that child's messages.
func (c *conversation) receiveCollaboration(n notification) {
	item := n.Item.collaborationItem
	owner := c.turn
	if owner == nil || owner.subagentsClosed || item.SenderThreadID != c.thread ||
		n.Item.ID == "" || len(n.Item.ID) > 128 || len(item.ReceiverThreads) > maxAgentAttempts {
		return
	}
	changed := false
	if dispatchesSubagent(n.Item.Tool) {
		var attempt *subagentAttempt
		for _, a := range c.subagents.attempts {
			if a.owner == owner && a.call == n.Item.ID {
				attempt = a
				break
			}
		}
		var child string
		if len(item.ReceiverThreads) == 1 && validChildID(item.ReceiverThreads[0]) {
			child = item.ReceiverThreads[0]
		}
		if attempt != nil && attempt.childThread != "" && child != "" && attempt.childThread != child {
			return
		}
		// Some releases announce the child turn before completing spawn.
		native := c.latestSubagent(child, owner)
		if native != nil && native != attempt && native.call == "" {
			if attempt != nil {
				c.subagents.attempts = slices.DeleteFunc(c.subagents.attempts, func(a *subagentAttempt) bool {
					return a == attempt
				})
			}
			attempt = native
		}
		if attempt == nil {
			attempt = c.newSubagent(owner)
		}
		attempt.reported, attempt.call = true, n.Item.ID
		if attempt.childThread == "" {
			attempt.childThread = child
		}
		if attempt.active() {
			switch item.Status {
			case "failed":
				attempt.status = "failed"
			case "interrupted":
				attempt.status = "cancelled"
			default:
				if attempt.childThread != "" {
					attempt.status = "running"
				}
			}
		}
		changed = true
	}
	for _, child := range item.ReceiverThreads {
		state, ok := item.AgentsStates[child]
		if !ok {
			continue
		}
		if a := c.latestSubagent(child, nil); a != nil && a.reported && !a.owner.subagentsClosed && a.active() {
			a.status = collaborationStatus(state.Status, a.status)
			changed = true
		}
	}
	if changed {
		c.publishSubagents()
	}
}

func (c *conversation) latestSubagent(child string, owner *turnState) *subagentAttempt {
	if child != "" {
		for i := len(c.subagents.attempts) - 1; i >= 0; i-- {
			a := c.subagents.attempts[i]
			if a.childThread == child && (owner == nil || a.owner == owner) {
				return a
			}
		}
	}
	return nil
}

func (c *conversation) receiveChild(method string, n notification) {
	if c.thread == "" || !validChildID(n.ThreadID) || c.closing || c.ctx.Err() != nil {
		return
	}
	turnID := n.TurnID
	if method == "turn/started" || method == "turn/completed" {
		turnID = n.Turn.ID
	}
	if turnID == "" || len(turnID) > 128 {
		return
	}
	var attempt *subagentAttempt
	for _, a := range c.subagents.attempts {
		if a.childThread == n.ThreadID && a.childTurn == turnID {
			attempt = a
			break
		}
	}
	if attempt == nil {
		if method == "turn/started" {
			c.startChild(n.ThreadID, turnID)
		}
		return
	}
	if attempt.owner.subagentsClosed || attempt.childDone {
		return
	}
	switch method {
	case "item/completed":
		if n.Item.Type != "agentMessage" || n.Item.ID == "" || len(n.Item.ID) > 128 ||
			n.Item.ID == attempt.lastItem || strings.TrimSpace(n.Item.Text) == "" {
			return
		}
		text := subagentText(n.Item.Text, 2048)
		if len(attempt.messages) == maxChildMessages {
			attempt.messages = slices.Delete(attempt.messages, 0, 1)
		}
		attempt.messages = append(attempt.messages, text)
		attempt.lastItem = n.Item.ID
	case "turn/completed":
		attempt.childDone = true
		switch n.Turn.Status {
		case "completed":
			attempt.status = "completed"
		case "interrupted":
			attempt.status = "cancelled"
		default:
			attempt.status = "failed"
		}
	default:
		return
	}
	if attempt.verified {
		c.publishSubagents()
	}
}

func (c *conversation) startChild(thread, turn string) {
	owner := c.turn
	if owner == nil || owner.id == "" || owner.subagentsClosed || c.subagents.readers >= maxAgentReaders {
		return
	}
	previous := c.latestSubagent(thread, nil)
	// The native child metadata identifies its parent thread, not the
	// dispatching turn. After interruption, require a current turn's
	// explicit receiver to distinguish new work from a late old launch.
	if c.subagents.requiresBinding && (previous == nil || previous.owner != owner || previous.call == "") {
		return
	}
	a := previous
	if a == nil || a.owner != owner || a.childTurn != "" {
		a = c.newSubagent(owner)
	}
	a.childThread, a.childTurn, a.status = thread, turn, "running"
	if previous != nil && previous.verified {
		a.name, a.task, a.verified = previous.name, previous.task, true
		c.publishSubagents()
		return
	}
	// Reading metadata only for an observed child candidate keeps the
	// browser from requesting arbitrary thread IDs or persisted history.
	c.subagents.readers++
	go c.verifyChild(a, c.thread, thread, turn)
}

func (c *conversation) verifyChild(a *subagentAttempt, parent, child, turn string) {
	ctx, cancel := context.WithTimeout(c.ctx, 3*time.Second)
	defer cancel()
	var response struct {
		Thread struct {
			ID, ParentThreadID, Cwd, AgentNickname string
			Source                                 struct {
				SubAgent struct {
					Spawn struct {
						Task string `json:"agent_path"`
					} `json:"thread_spawn"`
				}
			}
		}
	}
	err := c.request(ctx, "thread/read", map[string]any{"threadId": child, "includeTurns": false}, &response)
	meta := response.Thread
	relative, pathErr := filepath.Rel(c.dir, meta.Cwd)
	valid := err == nil && meta.ID == child && meta.ParentThreadID == parent && pathErr == nil && relative == "."
	c.mu.Lock()
	defer c.mu.Unlock()
	c.subagents.readers--
	if !slices.Contains(c.subagents.attempts, a) || a.owner.subagentsClosed ||
		a.childThread != child || a.childTurn != turn || c.thread != parent || c.closing || c.ctx.Err() != nil {
		return
	}
	if !valid {
		a.messages = nil
		a.childDone = true
		a.status = "unavailable"
		if a.reported {
			c.publishSubagents()
		}
		return
	}
	a.verified = true
	a.name = subagentText(meta.AgentNickname, 128)
	if a.task == "" {
		a.task = subagentText(meta.Source.SubAgent.Spawn.Task, 1024)
	}
	c.publishSubagents()
}

func (c *conversation) endSubagents(owner *turnState, status string) {
	if owner != nil {
		owner.subagentsClosed = true
		c.subagents.requiresBinding = true
	}
	changed := false
	for _, a := range c.subagents.attempts {
		if (owner == nil || a.owner == owner) && a.active() {
			a.status = status
			changed = changed || a.reported || a.verified
		}
	}
	if changed {
		c.publishSubagents()
	}
}

func dispatchesSubagent(tool string) bool {
	switch tool {
	case "spawnAgent", "followupTask", "resumeAgent", "sendInput", "sendMessage":
		return true
	default:
		return false
	}
}

func validChildID(id string) bool {
	return len(id) > 0 && len(id) <= 128
}

func subagentText(text string, maxBytes int) string {
	text = strings.TrimSpace(text)
	if len(text) > maxBytes {
		return strings.ToValidUTF8(text[:maxBytes], "") + "…"
	}
	return text
}

func collaborationStatus(status, fallback string) string {
	switch status {
	case "pendingInit":
		return "pending"
	case "running":
		return "running"
	case "completed":
		return "completed"
	case "interrupted", "shutdown":
		return "cancelled"
	case "errored":
		return "failed"
	case "notFound":
		return "unavailable"
	default:
		return fallback
	}
}
