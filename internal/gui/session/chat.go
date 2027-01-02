package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/diag"
	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/drivers/claude"
	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
)

const (
	maxChatEvents = 1024
	maxChatText   = 4 << 20
)

// diagnostics receives only the kind of protocol problem, never its content.
var diagnostics = diag.Default()

type chat struct {
	mu        sync.Mutex
	id        string
	project   string
	agent     string
	agentName string
	directory string
	branch    string
	workItem  WorkItem
	isolated  bool
	running   bool
	busy      bool
	session   drivers.Session
	cancel    context.CancelFunc
	events    []chatEvent
	eventText int
	sequence  uint64
	// evicted is the highest sequence the buffer pushed out for lack of room. A
	// reader behind it lost events; sequences merged away on purpose do not count.
	evicted       uint64
	pending       *pendingChatApproval
	queue         []*drivers.Approval
	capabilities  drivers.Capabilities
	approvalsSeen map[string]struct{}
	approvalTTL   time.Duration
	done          chan struct{}
	rules         *ChatRules
	rulesDir      string
	// readOnly refuses every edit request without showing it. Set from the chat
	// permissions control; it only ever makes the chat stricter.
	readOnly             bool
	turns                uint64
	handoffSnapshot      handoffSnapshot
	gitDiagnostic        *gitDiagnosticChallenge
	gitDiagnosticRunning bool
	// models is what the agent said it offers; empty until it reports.
	models []drivers.ModelOption
	// permissionMode is the agent's own mode last applied from the chat ("" = how it started).
	permissionMode string
	// todos and costUSD are the agent's own task list and running cost, shown in the inspector.
	todos   []drivers.Todo
	costUSD *float64
	jobs    []drivers.Job
	// tokens is what the agent reported using so far; nil until it reports any.
	tokens *TokenTotals
	// context is how full the agent's context window is, as it last reported; nil until it does.
	context *ContextUse
	// commands is the "/" menu, built from what the agent reported.
	commands []ChatCommand
	// persisted: the conversation is saved by the agent, so it can be resumed.
	// hooks: the chat runs the project's hooks and local settings.
	// agentSessionID is the id the agent gave the conversation, once it reports it.
	persisted, hooks bool
	agentSessionID   string
	// uploads is the folder of the files uploaded to this chat; nil when it takes none.
	uploads *chatUploads
}

type chatEvent struct {
	Sequence uint64 `json:"sequence"`
	drivers.Event
}

func chatTextSize(event drivers.Event) int {
	size := len(event.Type) + len(event.Text) + len(event.RequestID) + len(event.Decision) + len(event.Reason) +
		len(event.ID) + len(event.Detail) + len(event.Output) + len(event.Parent) + len(event.CommandStatus)
	for _, artifact := range event.TextArtifacts {
		size += len(artifact.Name) + len(artifact.Text)
	}
	if event.WebSearch != nil {
		for _, source := range event.WebSearch.Sources {
			size += len(source.URL) + len(source.Host) + len(source.Title)
		}
	}
	if event.Usage != nil {
		size += len(event.Usage.Model)
	}
	return size
}

type chatSession struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Directory string `json:"directory"`
	Agent     string `json:"agent"`
	AgentName string `json:"agentName"`
	Branch    string `json:"branch,omitempty"`
	Isolated  bool   `json:"isolated,omitempty"`
	Running   bool   `json:"running"`
	// Activity is working, blocked (waiting for the person) or idle. Empty when closed.
	Activity string `json:"activity,omitempty"`
	// Turns counts the turns that ended, so a turn shorter than the interval at
	// which the panel asks is still noticed.
	Turns          uint64   `json:"turns,omitempty"`
	WorkItem       WorkItem `json:"workItem,omitzero"`
	Persisted      bool     `json:"persisted,omitempty"`
	AgentSessionID string   `json:"agentSessionId,omitempty"`
}

type chatOutput struct {
	ID           string                  `json:"id"`
	Session      *chatSession            `json:"session,omitempty"`
	Events       []chatEvent             `json:"events"`
	Pending      *pendingChatApproval    `json:"pending,omitempty"`
	Running      bool                    `json:"running"`
	Busy         bool                    `json:"busy"`
	ActiveTurnID string                  `json:"activeTurnId,omitempty"`
	HasMore      bool                    `json:"hasMore"`
	Dropped      bool                    `json:"dropped"`
	Details      *drivers.SessionDetails `json:"details,omitempty"`
	Rules        *ChatRules              `json:"rules,omitempty"`
	// ReadOnly reports the permission level the person chose in this chat.
	ReadOnly bool `json:"readOnly"`
	// PermissionMode is the agent's own mode last applied from the chat; empty means its starting mode.
	PermissionMode string                `json:"permissionMode,omitempty"`
	Models         []drivers.ModelOption `json:"models,omitempty"`
	// Todos is the agent's task list; CostUSD its running cost (an estimate under a subscription).
	Todos   []drivers.Todo `json:"todos,omitempty"`
	CostUSD *float64       `json:"costUsd,omitempty"`
	// Jobs are the commands and subagents running in the background right now.
	Jobs []drivers.Job `json:"jobs,omitempty"`
	// Tokens is the agent-reported total used in this chat; absent when the agent reports none.
	Tokens *TokenTotals `json:"tokens,omitempty"`
	// Context is the share of the context window in use; absent when the agent reports none.
	Context *ContextUse `json:"context,omitempty"`
	// Commands is the agent's own list of "/" commands and skills, Active Stack ones marked.
	Commands []ChatCommand `json:"commands,omitempty"`
	Activity string        `json:"activity,omitempty"`
	// Persisted says the conversation is saved by the agent (resumable); AgentSessionID is its id.
	Persisted      bool   `json:"persisted,omitempty"`
	AgentSessionID string `json:"agentSessionId,omitempty"`
	// Hooks says the chat runs the project's hooks and local settings.
	Hooks bool `json:"hooks,omitempty"`
	// PermissionLevels lists what this chat's agent lets the person choose.
	// Empty means the agent cannot edit, so there is nothing to choose.
	PermissionLevels []string                 `json:"permissionLevels,omitempty"`
	Planning         *drivers.PlanningState   `json:"planning,omitempty"`
	Goal             *drivers.ThreadGoalState `json:"goal,omitempty"`
}

// ConfigureClaudeChat uses the CLI program selected from the catalog.
func (m *Manager) ConfigureClaudeChat() {
	if program, ok := m.programs["claude"]; ok {
		driver := claude.NewPermissionVerification(program.Bin)
		if os.Getenv("ACTIVE_STACK_CLAUDE_VERIFY_PERMISSIONS") == "0" {
			driver = claude.New(program.Bin)
		}
		m.AddDriver(driver)
		go func() {
			if models, err := claude.DiscoverModels(context.Background(), program.Bin); err == nil {
				reportModels("claude", models)
				m.mu.Lock()
				m.claudeModels = models
				m.mu.Unlock()
			}
		}()
	}
}

func reportModels(agent string, models []drivers.ModelOption) {
	ids := make([]string, len(models))
	names := make(map[string]string, len(models))
	for i, m := range models {
		ids[i], names[m.ID] = m.ID, m.Name
	}
	preferences.ReportModels(agent, ids, names)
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

func (m *Manager) listChats(project string) []chatSession {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []chatSession{}
	for _, c := range m.chats {
		if c.project != project {
			continue
		}
		c.mu.Lock()
		meta := c.metadata(c.running)
		meta.Activity, meta.Turns = c.activity(), c.turns
		out = append(out, meta)
		c.mu.Unlock()
	}
	slices.SortFunc(out, func(a, b chatSession) int { return strings.Compare(a.ID, b.ID) })
	return out
}

// Only the supplied running snapshot can change after publication.
func (c *chat) metadata(running bool) chatSession {
	meta := chatSession{ID: c.id, ProjectID: c.project, Directory: c.directory,
		Agent: c.agent, AgentName: c.agentName, Branch: c.branch, Isolated: c.isolated, Running: running, WorkItem: c.workItem}
	if c.agent == codexAgentID {
		meta.Persisted, meta.AgentSessionID = c.persisted, c.agentSessionID
	}
	return meta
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
	directory   string
	branch      string
	codexThread string
	cancel      context.CancelFunc
	done        chan struct{}
}

type modelChatStarter interface {
	StartWithModel(context.Context, drivers.SessionSpec, string) (drivers.Session, error)
}

type selectionChatStarter interface {
	StartWithSelection(context.Context, drivers.SessionSpec, drivers.ModelSelection) (drivers.Session, error)
}

// chatOptions are the person's choices about what a chat keeps and runs.
type chatOptions struct {
	persist      bool
	resumeID     string
	hooks        *bool
	confirmHooks bool
	handoff      *handoffRequest
}

// errHooksConfirmation: the project has not yet confirmed that chats run its hooks and local rules.
var errHooksConfirmation = errors.New("hooks need confirmation")

func (m *Manager) startChat(request context.Context, project, agent string, choice DirectoryChoice, allowShared bool, item *WorkItem, selection drivers.ModelSelection) (*chat, error) {
	return m.startChatWith(request, project, agent, choice, allowShared, item, selection, chatOptions{})
}

// resolveHooks decides whether this chat runs the project's hooks and local
// settings. Without a preference store the chat keeps the private profile.
func (m *Manager) resolveHooks(project string, opts chatOptions) (bool, error) {
	if m.preferences == nil {
		return false, nil
	}
	saved, err := m.preferences.ProjectChat(project)
	if err != nil {
		return false, nil
	}
	changed := false
	if opts.hooks != nil && (saved.Hooks == nil || *saved.Hooks != *opts.hooks) {
		value := *opts.hooks
		saved.Hooks, changed = &value, true
	}
	hooks := saved.HooksEnabled()
	if hooks && !saved.HooksConfirmed {
		if !opts.confirmHooks {
			return false, errHooksConfirmation
		}
		saved.HooksConfirmed, changed = true, true
	}
	if changed {
		// The choice holds for this chat even when it cannot be stored.
		_ = m.preferences.SaveProjectChat(project, saved)
	}
	return hooks, nil
}

func (m *Manager) startChatWith(request context.Context, project, agent string, choice DirectoryChoice, allowShared bool, item *WorkItem, selection drivers.ModelSelection, opts chatOptions) (*chat, error) {
	workItem, err := item.validated()
	if err != nil {
		return nil, err
	}
	root, err := m.resolver.OpenProject(project)
	if err != nil {
		return nil, chatStartFailure("project_unavailable")
	}
	defer root.Close()
	if err := m.validateChatModel(request, agent, selection); err != nil {
		return nil, err
	}
	hooks := false
	if agent == "claude" {
		if hooks, err = m.resolveHooks(project, opts); err != nil {
			return nil, err
		}
	}
	directory := root.Name()
	resumeCodex := agent == codexAgentID && opts.resumeID != ""
	if opts.resumeID != "" {
		if choice != DirectoryCurrent {
			return nil, ErrInvalid
		}
		switch agent {
		case "claude":
			if !agentSessionPattern.MatchString(opts.resumeID) ||
				!slices.ContainsFunc(listTranscripts(directory), func(t TranscriptInfo) bool { return t.ID == opts.resumeID }) {
				return nil, ErrInvalid
			}
		case codexAgentID:
			if len(opts.resumeID) > 96 {
				return nil, ErrInvalid
			}
			directory, err = m.codexResumeDirectory(request, root, project, opts.resumeID)
			if err != nil {
				return nil, err
			}
		default:
			return nil, ErrInvalid
		}
	}
	resumeSource := ""
	if opts.handoff != nil {
		if !resumeCodex || directory != opts.handoff.source {
			return nil, errHandoffChanged
		}
		resumeSource, directory = directory, opts.handoff.Target
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, ErrUnavailable
	}
	id := hex.EncodeToString(random[:])
	life, cancel := context.WithCancel(context.Background())
	reservation := chatReservation{directory: directory, cancel: cancel, done: make(chan struct{})}
	if resumeCodex {
		reservation.codexThread = opts.resumeID
	}
	driver, err := m.reserveChat(id, agent, choice, allowShared, selection != (drivers.ModelSelection{}), &reservation)
	if err != nil {
		cancel()
		return nil, err
	}
	defer close(reservation.done)
	if choice == DirectoryCurrent {
		reservation.branch = m.workspacePolicy.describe(reservation.directory).Branch
	}

	// The request can cancel initialization. A published chat has a longer
	// lifetime and is cancelled by the session manager or its own exit.
	stopRequest := context.AfterFunc(request, cancel)
	if request.Err() != nil {
		cancel()
	}
	spec := drivers.SessionSpec{Directory: reservation.directory, ResumeSource: resumeSource}
	if agent == codexAgentID {
		spec.ProjectID = project
	}
	if agent == "claude" {
		spec.Hooks = hooks
	}
	if agent == "claude" || agent == codexAgentID {
		spec.SessionID = opts.resumeID
		spec.Persist = opts.persist || opts.resumeID != ""
	}
	// A chat whose agent reads files by path gets its own upload folder.
	var uploads *chatUploads
	if driver.Capabilities().LocalFiles {
		if uploads = m.newUploads(id); uploads != nil {
			spec.FilesDir, spec.PathPrefix = uploads.dir, m.pdfBinDir()
		}
	}
	var rules *ChatRules
	var rulesDir string
	if agent == "claude" {
		spec.RulesFile, rulesDir, rules = prepareChatRules(reservation.directory)
	}
	var session drivers.Session
	configurable, supportsModel := driver.(modelChatStarter)
	model := selection.Model
	if model == "" {
		model = m.preferences.Model(agent)
	}
	starter, supportsSelection := driver.(selectionChatStarter)
	var finishHandoff func(bool) error
	if opts.handoff != nil {
		finishHandoff, err = m.prepareHandoff(request, opts.handoff)
	}
	switch {
	case err != nil:
	case selection != (drivers.ModelSelection{}) && supportsSelection:
		session, err = starter.StartWithSelection(life, spec, selection)
	case model != "" && supportsModel:
		session, err = configurable.StartWithModel(life, spec, model)
	default:
		session, err = driver.Start(life, spec)
	}
	stopRequest()

	var history []drivers.Event
	agentSessionID := spec.SessionID
	if err == nil && agent == codexAgentID && spec.Persist {
		if saved, ok := session.(drivers.SavedThreadSession); ok && saved.SavedThreadID() != "" &&
			(!resumeCodex || saved.SavedThreadID() == spec.SessionID) {
			agentSessionID = saved.SavedThreadID()
			history = saved.SavedHistory()
		} else {
			err = drivers.ErrProtocol
		}
	}
	if err == nil && agent == "claude" && opts.resumeID != "" {
		if transcripts, openErr := openTranscriptRoot(reservation.directory); openErr == nil {
			var model string
			history, model = readHistoryModel(transcripts, opts.resumeID)
			transcripts.Close()
			if learner, ok := session.(drivers.HistoryModelSession); ok && model != "" {
				learner.LearnHistoryModel(model)
			}
		}
	}
	if ls, ok := session.(drivers.LocalFilesSession); ok && uploads != nil && err == nil && !ls.AcceptsLocalFiles() {
		// The agent started without Read, so the folder would only sit unused.
		uploads.remove()
		uploads = nil
	}
	m.mu.Lock()
	if err == nil && request.Err() == nil && !m.closed {
		name := m.programs[agent].Name
		if name == "" {
			name = agent
		}
		c := &chat{id: id, project: project, agent: agent, agentName: name, directory: reservation.directory,
			branch: reservation.branch, workItem: workItem, isolated: choice == DirectoryIsolated || (resumeCodex && !sameDirectory(directory, root.Name())), running: true, session: session, cancel: cancel,
			capabilities: driver.Capabilities(), approvalTTL: drivers.ApprovalTTL, approvalsSeen: make(map[string]struct{}), done: make(chan struct{}), rules: rules, rulesDir: rulesDir,
			persisted: spec.Persist, hooks: spec.Hooks, agentSessionID: agentSessionID, uploads: uploads}
		if reporting, ok := session.(drivers.ModeReportingSession); ok {
			c.permissionMode = reporting.PermissionMode()
		}
		delete(m.startingChats, id)
		m.chats[id] = c
		// Not shared yet, so no chat lock is needed. The agent remembers the
		// conversation; this shows the person what was said.
		for _, event := range history {
			c.appendEvent(event)
		}
		m.consumption.Observe(id, agent, nil, time.Now())
		go m.watchChat(c)
		m.mu.Unlock()
		if finishHandoff != nil {
			_ = finishHandoff(true)
		}
		return c, nil
	}
	m.mu.Unlock()

	if rulesDir != "" {
		_ = os.RemoveAll(rulesDir)
	}
	cancel()
	if session != nil {
		_ = session.Close()
	}
	uploads.remove()
	if finishHandoff != nil {
		err = errors.Join(err, finishHandoff(false))
	}
	m.mu.Lock()
	delete(m.startingChats, id)
	closed := m.closed
	m.mu.Unlock()
	if closed || request.Err() != nil {
		return nil, ErrUnavailable
	}
	if errors.Is(err, drivers.ErrSavedThreadNotFound) {
		return nil, ErrNotFound
	}
	if opts.handoff != nil && err != nil {
		return nil, err
	}
	return nil, classifyChatStartFailure(err)
}

func (m *Manager) reserveChat(id, agent string, choice DirectoryChoice, allowShared, wantsModel bool, start *chatReservation) (drivers.AgentDriver, error) {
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
	if wantsModel {
		_, supportsModel := driver.(modelChatStarter)
		_, supportsSelection := driver.(selectionChatStarter)
		if !supportsModel && !supportsSelection {
			return nil, errInvalidModel
		}
	}
	if m.closed || len(m.sessions)+len(m.chats)+len(m.startingChats) >= maxSessions {
		return nil, ErrBusy
	}
	if start.codexThread != "" {
		for _, pending := range m.startingChats {
			if pending.codexThread == start.codexThread {
				return nil, ErrBusy
			}
		}
		for _, chat := range m.chats {
			if chat.agent == codexAgentID && chat.agentSessionID == start.codexThread {
				select {
				case <-chat.done:
				default:
					return nil, ErrBusy
				}
			}
		}
	}
	switch choice {
	case DirectoryCurrent:
		if !allowShared && m.countInDirectory(start.directory) != 0 {
			return nil, ErrSharedDirectory
		}
	case DirectoryIsolated:
		tree, err := m.workspacePolicy.create(start.directory, id)
		if err != nil {
			return nil, chatStartFailure("workspace_unavailable")
		}
		start.directory, start.branch = tree.path, tree.branch
	default:
		return nil, ErrInvalid
	}
	m.startingChats[id] = *start
	return driver, nil
}

func (m *Manager) watchChat(c *chat) {
	defer close(c.done)
	// The folder lives as long as the process: closing, stopping or a crash ends it.
	defer c.uploads.remove()
	if c.rulesDir != "" {
		defer os.RemoveAll(c.rulesDir)
	}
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
		if event.Type == "session.commands" {
			built := buildCommands(event.Catalog, managedSkills(c.agent))
			c.mu.Lock()
			c.commands = built
			if c.agent == "claude" && c.persisted && event.AgentSessionID != "" && agentSessionPattern.MatchString(event.AgentSessionID) {
				c.agentSessionID = event.AgentSessionID
			}
			var models []drivers.ModelOption
			if event.Catalog != nil {
				models = event.Catalog.Models
			}
			if len(models) != 0 {
				c.models = models
			}
			c.mu.Unlock()
			if len(models) != 0 {
				reportModels(c.agent, models)
			}
			continue
		}
		if event.Type == "todo.updated" || event.Type == "cost.reported" || event.Type == "background.updated" {
			c.mu.Lock()
			switch event.Type {
			case "todo.updated":
				c.todos = event.Todos
			case "background.updated":
				c.jobs = event.Jobs
			default:
				c.costUSD = event.CostUSD
			}
			c.mu.Unlock()
			continue
		}
		if event.Type == "permission.mode" {
			// The agent changed its own mode (a plan was approved): the selector follows.
			c.mu.Lock()
			if slices.Contains(c.capabilities.PermissionModes, event.Text) {
				c.permissionMode = event.Text
				c.appendEvent(drivers.Event{Type: event.Type, Text: event.Text})
			}
			c.mu.Unlock()
			continue
		}
		if event.Type == "session.failed" {
			// Why the chat ended, so the next report can be explained.
			diagnostics.Record(diag.Entry{Agent: c.agent, Kind: event.Type, Code: event.Text})
			continue
		}
		if event.Type == "protocol.warning" {
			diagnostics.Record(diag.Entry{Agent: c.agent, Kind: event.Type, Code: event.Text})
		}
		if event.Type == "usage.reported" && event.Usage != nil {
			m.consumption.Observe(c.id, c.agent, event.Usage, time.Now())
			c.mu.Lock()
			c.addTokens(event.Usage)
			c.mu.Unlock()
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
				c.nextApproval()
			} else if n := len(c.queue); n > 0 {
				c.queue = slices.DeleteFunc(c.queue, func(q *drivers.Approval) bool { return q.ID == event.RequestID })
				if len(c.queue) != n {
					c.recordDecision(event.RequestID, event.Decision, "driver")
				}
			}
		case "turn.completed", "turn.failed", "turn.cancelled":
			c.dropApprovals("turnEnded")
			c.appendEvent(event)
		default:
			c.appendEvent(event)
		}
		c.mu.Unlock()
	}
	c.mu.Lock()
	c.running = false
	c.busy = false
	c.dropApprovals("closed")
	c.mu.Unlock()
	_ = c.session.Close()
}

// appendEvent is called with the chat mutex held.
func (c *chat) appendEvent(event drivers.Event) {
	event.Approval = nil
	switch event.Type {
	case "turn.started":
		c.busy = true
	case "turn.completed", "turn.failed", "turn.cancelled":
		c.busy = false
		c.turns++
	}
	c.sequence++
	c.coalesce(event)
	size := chatTextSize(event)
	if size > maxChatText {
		// Keep a contiguous suffix so cursors can report the gap accurately.
		c.events = nil
		c.eventText = 0
		c.evicted = c.sequence
		return
	}
	remove := 0
	for len(c.events)-remove >= maxChatEvents || c.eventText+size > maxChatText {
		c.eventText -= chatTextSize(c.events[remove].Event)
		c.evicted = c.events[remove].Sequence
		remove++
	}
	c.events = slices.Delete(c.events, 0, remove)
	c.events = append(c.events, chatEvent{c.sequence, event})
	c.eventText += size
}

// coalesce keeps streaming from filling the buffer. A delta carries the whole
// text of its block so far, so it replaces the previous delta of that block; the
// completed text of a block replaces its deltas. The replaced event leaves a gap
// in the sequence, and the new one is read again by anyone who saw the old one.
// Callers hold c.mu.
func (c *chat) coalesce(event drivers.Event) {
	if event.ID == "" || (event.Type != "assistant.delta" && event.Type != "assistant.completed") {
		return
	}
	for i := len(c.events) - 1; i >= 0 && i >= len(c.events)-64; i-- {
		old := c.events[i].Event
		if old.Type != "assistant.delta" || old.ID != event.ID {
			continue
		}
		c.eventText -= chatTextSize(old)
		c.events = slices.Delete(c.events, i, i+1)
	}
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
	dropped := after < c.evicted
	offset := uint64(sort.Search(len(c.events), func(i int) bool { return c.events[i].Sequence > after }))
	end := min(offset+16, uint64(len(c.events)))
	var details *drivers.SessionDetails
	var planning *drivers.PlanningState
	if session, ok := c.session.(drivers.PlanningSession); ok {
		planning = session.PlanningState()
	}
	var goal *drivers.ThreadGoalState
	if session, ok := c.session.(drivers.ThreadGoalSession); ok {
		state := session.GoalState()
		goal = &state
	}
	if described, ok := c.session.(drivers.DescribedSession); ok {
		current := described.Details()
		if !current.Empty() {
			details = &current
		}
	}
	activeTurn := ""
	if steering, ok := c.session.(drivers.SteeringSession); ok && c.busy {
		activeTurn = steering.ActiveTurnID()
	}
	return chatOutput{ID: c.id, Events: append([]chatEvent{}, c.events[offset:end]...), ActiveTurnID: activeTurn,
		Pending: c.pending, Running: c.running, Busy: c.busy, HasMore: end < uint64(len(c.events)), Dropped: dropped, Details: details, Rules: c.rules, ReadOnly: c.readOnly, PermissionMode: c.permissionMode, Models: c.models, Todos: c.todos, CostUSD: c.costUSD, Jobs: c.jobs, Tokens: c.tokens.copy(), Context: c.context.copy(), Commands: c.commands, Activity: c.activity(), PermissionLevels: c.permissionLevels(),
		Persisted: c.persisted, AgentSessionID: c.agentSessionID, Hooks: c.hooks, Planning: planning, Goal: goal}, nil
}

// haltChat ends the chat's process but keeps it listed (not running).
func (m *Manager) haltChat(c *chat) error {
	_ = c.session.Close()
	<-c.done
	return nil
}

func (m *Manager) stopChat(c *chat) error {
	_ = c.session.Close()
	<-c.done
	m.mu.Lock()
	delete(m.chats, c.id)
	m.mu.Unlock()
	return nil
}

// TokenTotals are input and output tokens as the agent reported them. For
// Claude, Input counts only the new tokens: what it wrote to and read from the
// cache comes apart in CacheWrite and CacheRead, and all of it is processed.
type TokenTotals struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	CacheWrite int64 `json:"cacheWrite,omitempty"`
	CacheRead  int64 `json:"cacheRead,omitempty"`
}

func (t *TokenTotals) copy() *TokenTotals {
	if t == nil {
		return nil
	}
	c := *t
	return &c
}

// ContextUse is how many tokens the context holds out of the window the model has.
type ContextUse struct {
	Used   int64 `json:"used"`
	Window int64 `json:"window"`
}

func (u *ContextUse) copy() *ContextUse {
	if u == nil {
		return nil
	}
	c := *u
	return &c
}

// addTokens folds one usage report into the chat total. A cumulative report
// replaces the total; a per-turn report is added. Callers hold c.mu.
func (c *chat) addTokens(u *drivers.Usage) {
	if u != nil && u.ContextWindow != nil && u.ContextUsed != nil && *u.ContextWindow > 0 && *u.ContextUsed >= 0 {
		c.context = &ContextUse{Used: *u.ContextUsed, Window: *u.ContextWindow}
	}
	if u == nil || (u.InputTokens == nil && u.OutputTokens == nil) {
		return
	}
	if c.tokens == nil || u.Cumulative {
		c.tokens = &TokenTotals{}
	}
	// Only Claude reports the cache apart from the input. Codex counts its cached
	// tokens inside the input, so adding them would count them twice.
	if c.agent == "claude" {
		if u.CacheWriteInputTokens != nil && *u.CacheWriteInputTokens > 0 {
			c.tokens.CacheWrite += *u.CacheWriteInputTokens
		}
		if u.CachedInputTokens != nil && *u.CachedInputTokens > 0 {
			c.tokens.CacheRead += *u.CachedInputTokens
		}
	}
	if u.InputTokens != nil && *u.InputTokens > 0 {
		c.tokens.Input += *u.InputTokens
	}
	if u.OutputTokens != nil && *u.OutputTokens > 0 {
		c.tokens.Output += *u.OutputTokens
	}
}
