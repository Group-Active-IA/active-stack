package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/drivers/claude"
)

const maxChatEvents = 128

type chat struct {
	mu            sync.Mutex
	id            string
	project       string
	directory     string
	running       bool
	session       drivers.Session
	events        []chatEvent
	sequence      uint64
	pending       *pendingChatApproval
	capabilities  drivers.Capabilities
	approvalsSeen map[string]struct{}
	approvalTTL   time.Duration
	done          chan struct{}
}

type chatEvent struct {
	Sequence uint64 `json:"sequence"`
	drivers.Event
}

type chatOutput struct {
	ID      string               `json:"id"`
	Events  []chatEvent          `json:"events"`
	Pending *pendingChatApproval `json:"pending,omitempty"`
	Running bool                 `json:"running"`
	Dropped bool                 `json:"dropped"`
}

// ConfigureClaudeChat uses the CLI program selected from the catalog.
func (m *Manager) ConfigureClaudeChat() {
	if program, ok := m.programs["claude"]; ok {
		driver := claude.New(program.Bin)
		if os.Getenv("ACTIVE_STACK_CLAUDE_VERIFY_PERMISSIONS") == "1" {
			driver = claude.NewPermissionVerification(program.Bin)
		}
		m.AddDriver(driver)
	}
}

func (m *Manager) AddDriver(driver drivers.AgentDriver) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.closed {
		m.drivers[string(driver.Agent())] = driver
	}
}

func (m *Manager) listChatDrivers() map[string]drivers.Capabilities {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]drivers.Capabilities)
	for name, driver := range m.drivers {
		out[name] = driver.Capabilities()
	}
	return out
}

func (m *Manager) startChat(project, agent string, choice DirectoryChoice, allowShared bool) (*chat, error) {
	root, err := m.resolver.OpenProject(project)
	if err != nil {
		return nil, ErrUnavailable
	}
	defer root.Close()
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, ErrUnavailable
	}
	id := hex.EncodeToString(random[:])
	m.mu.Lock()
	defer m.mu.Unlock()
	driver := m.drivers[agent]
	if driver == nil || !driver.Capabilities().Chat {
		return nil, ErrUnavailable
	}
	if m.closed || len(m.sessions)+len(m.chats) >= maxSessions {
		return nil, ErrBusy
	}
	directory := root.Name()
	if choice == DirectoryCurrent && !allowShared && m.countInDirectory(directory) != 0 {
		return nil, ErrSharedDirectory
	}
	var tree *ownedWorktree
	switch choice {
	case DirectoryCurrent:
	case DirectoryIsolated:
		tree, err = m.workspacePolicy.create(directory, id)
		if err != nil {
			return nil, ErrUnavailable
		}
		directory = tree.path
	default:
		return nil, ErrInvalid
	}
	ctx, spec := context.Background(), drivers.SessionSpec{Directory: directory}
	var session drivers.Session
	if model := m.preferences.Model(agent); model != "" {
		if configurable, ok := driver.(interface {
			StartWithModel(context.Context, drivers.SessionSpec, string) (drivers.Session, error)
		}); ok {
			session, err = configurable.StartWithModel(ctx, spec, model)
		} else {
			session, err = driver.Start(ctx, spec)
		}
	} else {
		session, err = driver.Start(ctx, spec)
	}
	if err != nil {
		if tree != nil {
			tree.removeClean()
		}
		return nil, ErrUnavailable
	}
	c := &chat{id: id, project: project, directory: directory, running: true, session: session,
		capabilities: driver.Capabilities(), approvalTTL: approvalLifetime, approvalsSeen: make(map[string]struct{}), done: make(chan struct{})}
	m.chats[id] = c
	go m.watchChat(c, tree)
	return c, nil
}

func (m *Manager) watchChat(c *chat, tree *ownedWorktree) {
	defer close(c.done)
	rejected := make(chan string, 8)
	defer close(rejected)
	go func() {
		for id := range rejected {
			denyChatApproval(c.session, id)
		}
	}()
events:
	for event := range c.session.Events() {
		c.mu.Lock()
		if event.Type == "approval.requested" {
			register, deny := c.trackApproval(event.Approval)
			if register {
				// The validated preview is exposed only while pending.
				c.appendEvent(drivers.Event{Type: event.Type, RequestID: event.Approval.ID})
			}
			c.mu.Unlock()
			if deny {
				// Drivers may wait for Events() to be drained before accepting a decision.
				select {
				case rejected <- event.Approval.ID:
				default:
					break events
				}
			}
			continue
		}
		switch event.Type {
		case "approval.resolved":
			if c.pending != nil && c.pending.ID == event.RequestID {
				c.clearApproval()
				c.recordDecision(event.RequestID, event.Decision, "driver")
			}
		case "turn.completed", "turn.failed", "turn.cancelled":
			if c.pending != nil {
				id := c.pending.ID
				c.clearApproval()
				c.recordDecision(id, "", "turnEnded")
			}
			c.appendEvent(event)
		default:
			c.appendEvent(event)
		}
		c.mu.Unlock()
	}
	c.mu.Lock()
	c.running = false
	if c.pending != nil {
		id := c.pending.ID
		c.clearApproval()
		c.recordDecision(id, "", "closed")
	}
	c.mu.Unlock()
	_ = c.session.Close()
	m.mu.Lock()
	defer m.mu.Unlock()
	if tree != nil && m.countInDirectory(tree.path) == 0 {
		tree.removeClean()
	}
}

// appendEvent is called with the chat mutex held.
func (c *chat) appendEvent(event drivers.Event) {
	event.Approval = nil
	c.sequence++
	if len(c.events) == maxChatEvents {
		c.events = append(c.events[:0], c.events[1:]...)
	}
	c.events = append(c.events, chatEvent{c.sequence, event})
}

func (m *Manager) getChat(project, id string) (*chat, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.chats[id]
	if c == nil || c.project != project {
		return nil, ErrNotFound
	}
	return c, nil
}

func (c *chat) output(after uint64) (chatOutput, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if after > c.sequence {
		return chatOutput{}, ErrInvalid
	}
	first := c.sequence - uint64(len(c.events))
	dropped := after < first
	offset := max(after, first) - first
	end := min(offset+16, uint64(len(c.events)))
	return chatOutput{ID: c.id, Events: append([]chatEvent{}, c.events[offset:end]...),
		Pending: c.pending, Running: c.running || end < uint64(len(c.events)), Dropped: dropped}, nil
}

func (m *Manager) stopChat(c *chat) error {
	_ = c.session.Close()
	<-c.done
	m.mu.Lock()
	delete(m.chats, c.id)
	m.mu.Unlock()
	return nil
}
