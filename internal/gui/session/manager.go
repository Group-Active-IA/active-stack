// Package session owns local interactive terminal processes for the GUI.
package session

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/consumption"
	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/pdftools"
	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
)

const (
	maxSessions = 8
	maxOutput   = 256 << 10
	maxChunk    = 16 << 10
	maxInput    = 4 << 10
)

var (
	ErrInvalid     = errors.New("invalid terminal request")
	ErrUnavailable = errors.New("terminal unavailable")
	ErrNotFound    = errors.New("terminal not found")
	ErrBusy        = errors.New("terminal busy")
)

type Program struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Bin  string `json:"-"`
}

type projectResolver interface {
	OpenProject(id string) (*os.Root, error)
}

type process interface {
	io.ReadWriteCloser
	Resize(cols, rows uint16) error
	Wait() error
}

type Session struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Directory string `json:"directory"`
	Agent     string `json:"agent"`
	AgentName string `json:"agentName"`
	Mode      string `json:"mode,omitempty"`
	Model     string `json:"model,omitempty"`
	Effort    string `json:"effort,omitempty"`
	// Profile is the agent chosen inside the program (OpenCode's --agent).
	Profile  string `json:"profile,omitempty"`
	Branch   string `json:"branch,omitempty"`
	Isolated bool   `json:"isolated,omitempty"`
	// WorktreeID names the managed worktree this session works in. It stays the
	// same when the conversation is relaunched under a new session id.
	WorktreeID string   `json:"worktreeId,omitempty"`
	Running    bool     `json:"running"`
	Archived   bool     `json:"archived"`
	WorkItem   WorkItem `json:"workItem,omitzero"`
	// AgentSessionID is the agent's own conversation id (Claude terminals only). It
	// is not a credential: it lets the same conversation be resumed later.
	AgentSessionID string `json:"agentSessionId,omitempty"`
	// StartedAt (unix ms) and Seq (1-based, per project, never reused while the
	// GUI runs) give tabs a stable order and name.
	StartedAt int64 `json:"startedAt,omitempty"`
	Seq       int   `json:"seq,omitempty"`
}

type Output struct {
	Data    []byte `json:"data"`
	Offset  uint64 `json:"offset"`
	Running bool   `json:"running"`
	Dropped bool   `json:"dropped"`
}

type Size struct {
	Columns uint16 `json:"columns"`
	Rows    uint16 `json:"rows"`
}

func (s Size) valid() bool {
	return s.Columns >= 2 && s.Columns <= 400 && s.Rows >= 2 && s.Rows <= 200
}

type active struct {
	mu           sync.Mutex
	info         Session
	store        *ContentStore
	proc         process
	input        chan []byte
	done         chan struct{}
	start        uint64
	data         []byte
	releaseQuota func()
}

type Manager struct {
	consumption      consumption.Store
	quotaRead        chan struct{}
	modelReads       chan struct{}
	savedThreadReads chan struct{}
	mu               sync.Mutex
	resolver         projectResolver
	programs         map[string]Program
	sessions         map[string]*active
	chats            map[string]*chat
	startingChats    map[string]chatReservation
	drivers          map[string]drivers.AgentDriver
	store            *ContentStore
	scheduledTasks   *scheduledTaskStore
	preferences      *preferences.Store
	claudeModels     []drivers.ModelOption // discovered by ConfigureClaudeChat; guarded by mu
	claudeQuotaExe   string
	claudeQuotaHome  string
	claudeQuota      *claudeQuotaStore
	seqs             map[string]int
	closed           bool
	workspacePolicy  workspacePolicy
	startProcess     func(string, []string, string, uint16, uint16) (process, error)
	// uploadsDir is ~/.active-stack/adjuntos and pdf the PDF tools; both empty until
	// ConfigureLocalFiles runs, so chats take no uploads by default.
	uploadsDir string
	pdf        *pdftools.Tools
	// hasConversation says whether Claude saved the conversation of this id, so a
	// relaunch has something to resume. Tests replace it.
	hasConversation func(string) bool

	openCodeRun          func(context.Context, string, ...string) ([]byte, error)
	openCodeConversation func(context.Context, string) (string, error)
	openCodeCatalogs     openCodeCache
	openCodeWarmed       atomic.Bool
}

func NewManager(resolver projectResolver, programs []Program, store ...*ContentStore) *Manager {
	home, _ := os.UserHomeDir()
	m := &Manager{startProcess: startTerminal, hasConversation: claudeConversationSaved, workspacePolicy: workspacePolicy{home}, resolver: resolver, programs: make(map[string]Program), sessions: make(map[string]*active)}
	m.quotaRead = make(chan struct{}, 1)
	m.modelReads = make(chan struct{}, 2)
	m.savedThreadReads = make(chan struct{}, 2)
	m.chats = make(map[string]*chat)
	m.startingChats = make(map[string]chatReservation)
	m.drivers = make(map[string]drivers.AgentDriver)
	if len(store) != 0 {
		m.store = store[0]
	}
	for _, program := range programs {
		m.programs[program.ID] = program
	}
	return m
}

// ConfigurePreferences is called before serving requests.
func (m *Manager) ConfigurePreferences(store *preferences.Store) {
	m.preferences = store
}

// ConfigureClaudeQuota enables the capability before serving requests. The
// observation store is created only when someone consents for a terminal.
func (m *Manager) ConfigureClaudeQuota(home string) {
	if !filepath.IsAbs(home) {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	m.claudeQuotaHome = home
	m.claudeQuotaExe = usableClaudeQuotaExecutable(exe)
}

func (m *Manager) launchDefaults() preferences.Values {
	if m.preferences == nil {
		return preferences.Values{}
	}
	prefs, err := m.preferences.Load()
	if err != nil {
		return preferences.Values{}
	}
	return prefs
}

func (m *Manager) Programs() []Program {
	out := []Program{}
	if !terminalSupported() {
		return out
	}
	for _, program := range m.programs {
		if _, err := exec.LookPath(program.Bin); err == nil {
			out = append(out, program)
		}
	}
	slices.SortFunc(out, func(a, b Program) int { return strings.Compare(a.Name, b.Name) })
	return out
}

func (m *Manager) List(projectID string) []Session {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Session{}
	seen := make(map[string]bool)
	for _, s := range m.sessions {
		if s.info.ProjectID == projectID {
			s.mu.Lock()
			out = append(out, s.info)
			seen[s.info.ID] = true
			s.mu.Unlock()
		}
	}
	if m.store != nil {
		for _, info := range m.store.List(projectID) {
			if !seen[info.ID] {
				out = append(out, info)
			}
		}
	}
	slices.SortFunc(out, func(a, b Session) int {
		if a.StartedAt != b.StartedAt {
			return cmp.Compare(a.StartedAt, b.StartedAt)
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out
}

func (m *Manager) describeWorkspace(directory string) Workspace {
	status := m.workspacePolicy.describe(directory)
	m.mu.Lock()
	defer m.mu.Unlock()
	status.Shared = m.countInDirectory(directory)
	return status
}

// countInDirectory is called only while m.mu is held.
func (m *Manager) countInDirectory(directory string) int {
	count := 0
	for _, start := range m.startingChats {
		if sameDirectory(directory, start.directory) {
			count++
		}
	}
	for _, c := range m.chats {
		c.mu.Lock()
		if c.running && sameDirectory(directory, c.directory) {
			count++
		}
		c.mu.Unlock()
	}
	for _, s := range m.sessions {
		s.mu.Lock()
		running, other := s.info.Running, s.info.Directory
		s.mu.Unlock()
		if running && sameDirectory(directory, other) {
			count++
		}
	}
	return count
}

func (m *Manager) Start(projectID, agent, mode string) (Session, error) {
	return m.StartIn(projectID, agent, mode, DirectoryCurrent, false)
}

func (m *Manager) StartIn(projectID, agent, mode string, choice DirectoryChoice, allowShared bool) (Session, error) {
	return m.start(projectID, agent, mode, nil, choice, allowShared, Size{}, nil, "", false)
}

func validSessionEffort(agent, effort string) bool {
	return effort == "" || slices.Contains(preferences.Efforts(agent), effort)
}

func validSessionModel(agent, model string) bool {
	return model == "" || slices.Contains(preferences.Models(agent), model)
}

func (m *Manager) start(projectID, agent, mode string, args []string, choice DirectoryChoice, allowShared bool, size Size, item *WorkItem, model string, shareClaudeQuota bool, opts ...startOption) (Session, error) {
	var option startOptions
	for _, apply := range opts {
		apply(&option)
	}
	program, ok := m.programs[agent]
	modeAllowed := mode == "" || mode == "SDD" || mode == "ODD" || (mode == ModeFoundation && len(args) != 0)
	if size == (Size{}) {
		size = Size{Columns: 100, Rows: 28}
	}
	if !ok || !modeAllowed || !validSessionModel(agent, model) || !validSessionEffort(agent, option.effort) || !size.valid() ||
		(choice != DirectoryCurrent && choice != DirectoryIsolated) {
		return Session{}, ErrInvalid
	}
	if shareClaudeQuota && (agent != claudeAgentID || mode == ModeFoundation || len(args) != 0 || m.claudeQuotaExe == "") {
		return Session{}, ErrInvalid
	}
	workItem, err := item.validated()
	if err != nil {
		return Session{}, err
	}
	path, err := exec.LookPath(program.Bin)
	if err != nil {
		return Session{}, ErrUnavailable
	}
	root, err := m.resolver.OpenProject(projectID)
	if err != nil {
		return Session{}, ErrUnavailable
	}
	defer root.Close()
	if !m.validOpenCodeProfile(context.Background(), root.Name(), agent, option.profile) {
		return Session{}, ErrInvalid
	}
	// The OpenCode conversation is prepared before taking the lock: both
	// commands can take seconds.
	openCodeID, openCodeDirectory := "", ""
	switch {
	case option.conversation != "":
		if agent != openCodeAgentID || choice != DirectoryCurrent || option.resume != nil {
			return Session{}, ErrInvalid
		}
		list, _, err := m.openCodeConversations(context.Background(), root.Name())
		if err != nil {
			return Session{}, err
		}
		i := slices.IndexFunc(list, func(c OpenCodeConversation) bool { return c.ID == option.conversation })
		if i < 0 {
			return Session{}, ErrNotFound
		}
		openCodeDirectory = list[i].directory
	case agent == openCodeAgentID && option.resume == nil && choice == DirectoryCurrent && len(args) == 0 && m.openCodeConversation != nil:
		// An isolated copy does not exist yet, so it opens without identity.
		if id, err := m.openCodeConversation(context.Background(), root.Name()); err == nil && openCodeSessionPattern.MatchString(id) {
			openCodeID = id
		}
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return Session{}, ErrUnavailable
	}
	id := hex.EncodeToString(random[:])

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || len(m.sessions)+len(m.chats)+len(m.startingChats) >= maxSessions {
		return Session{}, ErrBusy
	}
	directory := root.Name()
	resumed := option.resume
	if resumed != nil {
		directory = resumed.directory
	}
	if openCodeDirectory != "" {
		directory = openCodeDirectory
	}
	if choice == DirectoryCurrent && !allowShared && (resumed == nil || !resumed.record.Isolated) && m.countInDirectory(directory) != 0 {
		return Session{}, ErrSharedDirectory
	}
	var quotaSettings string
	var releaseQuota func()
	started := false
	if shareClaudeQuota {
		quotaSettings, releaseQuota, err = m.startClaudeQuotaCapture()
		if err != nil {
			return Session{}, ErrUnavailable
		}
		defer func() {
			if !started {
				releaseQuota()
			}
		}()
	}
	var tree *ownedWorktree
	var branch string
	if resumed != nil {
		branch = resumed.record.Branch
	} else if choice == DirectoryIsolated {
		tree, err = m.workspacePolicy.create(directory, id)
		if err != nil {
			return Session{}, ErrUnavailable
		}
		directory, branch = tree.path, tree.branch
	} else {
		branch = m.workspacePolicy.describe(directory).Branch
	}
	if len(args) == 0 {
		if model == "" {
			model = m.preferences.Model(agent)
		}
		if model != "" {
			args = []string{"--model", model}
		}
		if option.effort != "" {
			args = append(args, "--effort", option.effort)
		}
		if option.profile != "" {
			args = append(args, "--agent", option.profile)
		}
		if opened := cmp.Or(option.conversation, openCodeID); opened != "" {
			args = append(args, "--session", opened)
		}
	}
	// Only a conversation the panel created is kept as the tab's identity.
	agentSessionID := openCodeID
	if agent == openCodeAgentID && resumed != nil {
		agentSessionID = resumed.record.AgentSessionID
	}
	if agent == claudeAgentID && program.Bin != "" {
		if resumed != nil {
			agentSessionID = resumed.record.AgentSessionID
		} else if agentSessionID, err = newUUID(); err != nil {
			return Session{}, ErrUnavailable
		} else {
			args = append(args, "--session-id", agentSessionID)
		}
	}
	if shareClaudeQuota {
		args = append(args, "--settings", quotaSettings)
	}
	terminal, err := m.startProcess(path, args, directory, size.Columns, size.Rows)
	if err != nil {
		return Session{}, ErrUnavailable
	}
	started = true
	if m.seqs == nil {
		m.seqs = make(map[string]int)
	}
	if _, seeded := m.seqs[projectID]; !seeded && m.store != nil {
		// Records from earlier runs keep their number; new sessions continue after them.
		for _, previous := range m.store.List(projectID) {
			m.seqs[projectID] = max(m.seqs[projectID], previous.Seq)
		}
	}
	if resumed == nil {
		m.seqs[projectID]++
	}
	info := Session{
		StartedAt: time.Now().UnixMilli(), Seq: m.seqs[projectID],
		ID: id, ProjectID: projectID, Directory: directory, Agent: agent, AgentName: program.Name,
		Mode: mode, Model: model, Effort: option.effort, Profile: option.profile, Running: true, Branch: branch, Isolated: tree != nil, WorkItem: workItem,
		AgentSessionID: agentSessionID,
	}
	if tree != nil {
		info.WorktreeID = id
	}
	if resumed != nil {
		info.Isolated = resumed.record.Isolated
		info.WorktreeID = resumed.record.WorktreeID
		if info.Isolated && info.WorktreeID == "" {
			info.WorktreeID = resumed.record.ID // records from before this field
		}
		info.Seq, info.StartedAt = resumed.record.Seq, resumed.record.StartedAt
	}
	if m.store != nil {
		_ = m.store.Record(info)
	}
	s := &active{store: m.store, info: info, proc: terminal, input: make(chan []byte, 32), done: make(chan struct{}), releaseQuota: releaseQuota}
	m.sessions[id] = s
	go s.run()
	return info, nil
}

func (s *active) run() {
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		buf := make([]byte, 8192)
		for {
			n, err := s.proc.Read(buf)
			if n > 0 {
				s.mu.Lock()
				s.data = append(s.data, buf[:n]...)
				if excess := len(s.data) - maxOutput; excess > 0 {
					copy(s.data, s.data[excess:])
					s.data = s.data[:maxOutput]
					s.start += uint64(excess)
				}
				s.mu.Unlock()
				if s.store != nil {
					_ = s.store.Append(s.info.ProjectID, s.info.ID, buf[:n])
				}
			}
			if err != nil {
				return
			}
		}
	}()
	go func() {
		for {
			select {
			case data := <-s.input:
				if _, err := s.proc.Write(data); err != nil {
					return
				}
			case <-s.done:
				return
			}
		}
	}()
	_ = s.proc.Wait()
	if s.releaseQuota != nil {
		s.releaseQuota()
	}
	if terminal, ok := s.proc.(interface{ drainAfterExit(<-chan struct{}) }); ok {
		terminal.drainAfterExit(readDone)
	}
	_ = s.proc.Close()
	<-readDone
	s.mu.Lock()
	s.info.Running = false
	s.mu.Unlock()
	close(s.done)
}

func (m *Manager) get(id string) *active {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sessions[id]
}

func (m *Manager) Output(id string, offset uint64) (Output, error) {
	s := m.get(id)
	if s == nil {
		return Output{}, ErrNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	dropped := offset < s.start
	offset = max(offset, s.start)
	total := s.start + uint64(len(s.data))
	if offset > total {
		return Output{}, ErrInvalid
	}
	end := min(total, offset+maxChunk)
	return Output{Data: append([]byte{}, s.data[offset-s.start:end-s.start]...),
		Offset: end, Dropped: dropped, Running: s.info.Running || end < total}, nil
}

func (m *Manager) Write(id string, data []byte) error {
	s := m.get(id)
	if s == nil {
		return ErrNotFound
	}
	if len(data) == 0 || len(data) > maxInput {
		return ErrInvalid
	}
	select {
	case <-s.done:
		return ErrNotFound
	default:
	}
	select {
	case s.input <- slices.Clone(data):
		return nil
	default:
		return ErrBusy
	}
}

func (m *Manager) Resize(id string, cols, rows uint16) error {
	s := m.get(id)
	if s == nil {
		return ErrNotFound
	}
	if !(Size{Columns: cols, Rows: rows}).valid() {
		return ErrInvalid
	}
	if err := s.proc.Resize(cols, rows); err != nil {
		return ErrUnavailable
	}
	return nil
}

func (m *Manager) Stop(id string) error {
	m.mu.Lock()
	s := m.sessions[id]
	m.mu.Unlock()
	if s == nil {
		return ErrNotFound
	}
	_ = s.proc.Close()
	<-s.done
	return nil
}

// StopIn ends the process of a project's session but keeps it listed (as not
// running) until it is forgotten, so its output stays readable.
func (m *Manager) StopIn(projectID, id string) error {
	if !historyID(projectID) || !historyID(id) {
		return ErrInvalid
	}
	s := m.get(id)
	if s == nil || s.info.ProjectID != projectID {
		return ErrNotFound
	}
	return m.Stop(id)
}

// Close terminates all processes, including when the GUI server shuts down
// without a browser client. The manager refuses starts after shutdown.
func (m *Manager) Close() {
	m.mu.Lock()
	m.closed = true
	starting := make([]<-chan struct{}, 0, len(m.startingChats))
	for _, start := range m.startingChats {
		start.cancel()
		starting = append(starting, start.done)
	}
	chats := make([]*chat, 0, len(m.chats))
	for _, c := range m.chats {
		chats = append(chats, c)
	}
	active := make([]*active, 0, len(m.sessions))
	for _, current := range m.sessions {
		active = append(active, current)
	}
	m.mu.Unlock()
	for _, c := range chats {
		_ = m.stopChat(c)
	}
	for _, s := range active {
		_ = s.proc.Close()
	}
	for _, s := range active {
		<-s.done
	}
	for _, done := range starting {
		<-done
	}
	m.mu.Lock()
	m.sessions = nil
	m.pdf.Close()
	if m.claudeQuota != nil {
		m.claudeQuota.close()
	}
	m.mu.Unlock()
}
