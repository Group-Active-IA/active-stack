package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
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
	agent         string
	directory     string
	running       bool
	session       drivers.Session
	cancel        context.CancelFunc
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
	ID      string                  `json:"id"`
	Events  []chatEvent             `json:"events"`
	Pending *pendingChatApproval    `json:"pending,omitempty"`
	Running bool                    `json:"running"`
	Dropped bool                    `json:"dropped"`
	Details *drivers.SessionDetails `json:"details,omitempty"`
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

type chatStartFailure string

func (e chatStartFailure) Error() string { return string(e) }
func (e chatStartFailure) Unwrap() error { return ErrUnavailable }

func classifyChatStartFailure(err error) chatStartFailure {
	switch {
	case errors.Is(err, drivers.ErrExecutableNotFound):
		return "agent_missing"
	case errors.Is(err, drivers.ErrLaunch):
		return "agent_launch"
	case errors.Is(err, drivers.ErrProtocol):
		return "agent_protocol"
	case errors.Is(err, drivers.ErrSubscription):
		return "agent_subscription"
	case errors.Is(err, drivers.ErrSessionPolicy):
		return "agent_policy"
	default:
		return "agent_start"
	}
}

type chatReservation struct {
	directory string
	cancel    context.CancelFunc
	done      chan struct{}
}

func (m *Manager) startChat(request context.Context, project, agent string, choice DirectoryChoice, allowShared bool) (*chat, error) {
	root, err := m.resolver.OpenProject(project)
	if err != nil {
		return nil, chatStartFailure("project_unavailable")
	}
	defer root.Close()
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, ErrUnavailable
	}
	id := hex.EncodeToString(random[:])
	life, cancel := context.WithCancel(context.Background())
	reservation := chatReservation{directory: root.Name(), cancel: cancel, done: make(chan struct{})}
	driver, err := m.reserveChat(id, agent, choice, allowShared, &reservation)
	if err != nil {
		cancel()
		return nil, err
	}
	defer close(reservation.done)

	// The request can cancel initialization. A published chat has a longer
	// lifetime and is cancelled by the session manager or its own exit.
	stopRequest := context.AfterFunc(request, cancel)
	if request.Err() != nil {
		cancel()
	}
	spec := drivers.SessionSpec{Directory: reservation.directory}
	var session drivers.Session
	configurable, supportsModel := driver.(interface {
		StartWithModel(context.Context, drivers.SessionSpec, string) (drivers.Session, error)
	})
	if model := m.preferences.Model(agent); model != "" && supportsModel {
		session, err = configurable.StartWithModel(life, spec, model)
	} else {
		session, err = driver.Start(life, spec)
	}
	stopRequest()

	m.mu.Lock()
	if err == nil && request.Err() == nil && !m.closed {
		c := &chat{id: id, project: project, agent: agent, directory: reservation.directory, running: true, session: session, cancel: cancel,
			capabilities: driver.Capabilities(), approvalTTL: approvalLifetime, approvalsSeen: make(map[string]struct{}), done: make(chan struct{})}
		delete(m.startingChats, id)
		m.chats[id] = c
		m.consumption.Observe(id, agent, nil, time.Now())
		go m.watchChat(c)
		m.mu.Unlock()
		return c, nil
	}
	m.mu.Unlock()

	cancel()
	if session != nil {
		_ = session.Close()
	}
	m.mu.Lock()
	delete(m.startingChats, id)
	closed := m.closed
	m.mu.Unlock()
	if closed || request.Err() != nil {
		return nil, ErrUnavailable
	}
	return nil, classifyChatStartFailure(err)
}

func (m *Manager) reserveChat(id, agent string, choice DirectoryChoice, allowShared bool, start *chatReservation) (drivers.AgentDriver, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	driver := m.drivers[agent]
	if driver == nil {
		if _, configured := m.programs[agent]; !configured {
			return nil, chatStartFailure("agent_missing")
		}
		return nil, chatStartFailure("agent_start")
	}
	if !driver.Capabilities().Chat {
		return nil, chatStartFailure("agent_policy")
	}
	if m.closed || len(m.sessions)+len(m.chats)+len(m.startingChats) >= maxSessions {
		return nil, ErrBusy
	}
	switch choice {
	case DirectoryCurrent:
		if !allowShared && m.countInDirectory(start.directory) != 0 {
			return nil, ErrSharedDirectory
		}
	case DirectoryIsolated:
		tree, err := m.workspacePolicy.create(start.directory, id)
		if err != nil {
			return nil, ErrUnavailable
		}
		start.directory = tree.path
	default:
		return nil, ErrInvalid
	}
	m.startingChats[id] = *start
	return driver, nil
}

func (m *Manager) watchChat(c *chat) {
	defer close(c.done)
	defer c.cancel()
	rejected := make(chan string, 8)
	defer close(rejected)
	go func() {
		for id := range rejected {
			denyChatApproval(c.session, id)
		}
	}()
events:
	for event := range c.session.Events() {
		if event.Type == "usage.reported" && event.Usage != nil {
			m.consumption.Observe(c.id, c.agent, event.Usage, time.Now())
		}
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
	var details *drivers.SessionDetails
	if described, ok := c.session.(drivers.DescribedSession); ok {
		current := described.Details()
		if current != (drivers.SessionDetails{}) {
			details = &current
		}
	}
	return chatOutput{ID: c.id, Events: append([]chatEvent{}, c.events[offset:end]...),
		Pending: c.pending, Running: c.running || end < uint64(len(c.events)), Dropped: dropped, Details: details}, nil
}

func (m *Manager) stopChat(c *chat) error {
	_ = c.session.Close()
	<-c.done
	m.mu.Lock()
	delete(m.chats, c.id)
	m.mu.Unlock()
	return nil
}
