// Package claude runs the official Claude Code CLI in structured mode.
package claude

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

const maxMessage = 64 << 10

// approvalTTL is how long a request waits for the person before it is denied.
const approvalTTL = 5 * time.Minute

// Driver defaults to conversation only. The edit verification profile is opt-in.
type Driver struct {
	binary             string
	edit               bool
	verifySubscription bool
}

func New(binary string) Driver { return Driver{binary: binary} }

// baseReadDeny keeps secret-looking files out of reach even when the person's
// own settings have no rule for them.
var baseReadDeny = []string{
	"Read(**/.env)", "Read(**/.env.*)", "Read(**/*.pem)", "Read(**/*.key)", "Read(**/*.p12)", "Read(**/*.pfx)",
	"Read(**/id_rsa)", "Read(**/id_ed25519)", "Read(**/.npmrc)", "Read(**/.netrc)", "Read(**/credentials*)",
}

// editSettings asks the panel about every Edit and Write. Read is available so
// Claude Code can satisfy its read-before-edit rule: it needs no approval inside
// the project folder, and the deny rules (the fixed list plus the person's own
// Read denials) keep protected files out of reach. Reads outside the folder are
// refused by Claude Code, and the driver denies any permission request that is
// not a reviewable Edit or Write.
func editSettings(personalDeny []string, hooks bool) string {
	deny := slices.Clone(baseReadDeny)
	for _, rule := range personalDeny {
		if !slices.Contains(deny, rule) {
			deny = append(deny, rule)
		}
	}
	doc := map[string]any{"permissions": map[string]any{"ask": []string{"Edit", "Write"}, "deny": deny}}
	if !hooks {
		doc["disableAllHooks"] = true
	}
	settings, _ := json.Marshal(doc)
	return string(settings)
}

// arguments is the command line of the structured Claude Code process. read
// says whether Read can be offered: it cannot when the person's Read denials
// could not be loaded, because they would not apply.
func arguments(edit bool, model string, personalDeny []string, read bool) []string {
	return buildArguments(edit, model, personalDeny, read, launchOptions{})
}

// launchOptions are the per-chat choices the person makes. The zero value is the
// private profile: nothing is saved and no hook or local setting runs.
type launchOptions struct {
	// persist keeps the conversation in ~/.claude so it can be resumed later.
	persist bool
	// resumeID is a saved conversation to continue; it implies persist.
	resumeID string
	// hooks loads the project's hooks and the local settings file, as Claude desktop does.
	hooks bool
	// filesDir is the chat's folder of uploaded files, added as a readable directory
	// when Read is offered. Nothing else outside the project becomes readable.
	filesDir string
}

var sessionIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func buildArguments(edit bool, model string, personalDeny []string, read bool, opts launchOptions) []string {
	args := []string{"--print", "--verbose", "--input-format", "stream-json", "--output-format", "stream-json"}
	resume := sessionIDPattern.MatchString(opts.resumeID)
	if !opts.persist && !resume {
		args = append(args, "--no-session-persistence")
	}
	if resume {
		args = append(args, "--resume", opts.resumeID)
	}
	sources := "user,project"
	if opts.hooks {
		sources = "user,project,local"
	}
	args = append(args, "--setting-sources", sources, "--include-partial-messages")
	if edit {
		tools := "Edit,Write"
		if read {
			// Glob only lists file names. Grep reads contents, so it comes only with Read:
			// Claude Code applies the Read deny rules to it as well.
			tools += ",Read,Glob,Grep"
		}
		// AskUserQuestion only shows the person a multiple-choice question.
		tools += ",AskUserQuestion"
		// The task list tools only keep the agent's own list (TodoWrite is the older
		// name; a CLI that does not know a name ignores it).
		tools += ",TaskCreate,TaskUpdate,TaskList,TaskGet,TodoWrite"
		// Bash and subagents work as in Claude Code itself: each use is shown to the
		// person with its command, and the permission mode decides whether it asks.
		tools += ",Bash,Task,Monitor,TaskStop"
		// ToolSearch lets the CLI defer MCP tools; web, skills and notebooks each go
		// through the panel's approval.
		tools += ",ToolSearch,WebSearch,WebFetch,Skill,NotebookEdit"
		// Plan mode: the plan is shown to the person before it is carried out.
		tools += ",EnterPlanMode,ExitPlanMode"
		args = append(args, "--permission-mode", "default", "--tools", tools, "--permission-prompt-tool", "stdio",
			"--settings", editSettings(personalDeny, opts.hooks), "--allow-dangerously-skip-permissions")
		if read && opts.filesDir != "" {
			// The chat's upload folder, so Read opens it without asking in any mode.
			args = append(args, "--add-dir", opts.filesDir)
		}
	} else {
		args = append(args, "--permission-mode", "plan", "--tools", "", "--settings", `{"disableAllHooks":true}`)
	}
	if model != "" {
		args = append(args, "--model", model)
	}
	return args
}

// NewPermissionVerification enables the existing mediated Edit/Write profile.
func NewPermissionVerification(binary string) Driver {
	return Driver{binary: binary, edit: true, verifySubscription: true}
}

func (d Driver) Agent() model.Agent { return model.AgentClaude }

func (d Driver) Capabilities() drivers.Capabilities {
	caps := drivers.Capabilities{Chat: true, Approvals: d.edit, Diff: d.edit, Usage: true, RememberPermissions: d.edit, Resume: d.edit}
	caps.Attachments = slices.Clone(attachmentTypes)
	caps.LocalFiles = d.edit
	if d.edit {
		caps.PermissionModes = PermissionModes()
	}
	return caps
}

func (d Driver) Start(ctx context.Context, spec drivers.SessionSpec) (drivers.Session, error) {
	return d.StartWithModel(ctx, spec, "")
}

func (d Driver) StartWithModel(ctx context.Context, spec drivers.SessionSpec, model string) (drivers.Session, error) {
	return d.StartWithSelection(ctx, spec, drivers.ModelSelection{Model: model})
}

// StartWithSelection starts the chat with a model alias and an effort level,
// both optional and checked against the lists the CLI accepts.
func (d Driver) StartWithSelection(ctx context.Context, spec drivers.SessionSpec, selection drivers.ModelSelection) (drivers.Session, error) {
	model := selection.Model
	if !selection.Valid() || (model != "" && !slices.Contains(preferences.Models(string(d.Agent())), model)) ||
		(selection.Effort != "" && !slices.Contains(preferences.Efforts(string(d.Agent())), selection.Effort)) {
		return nil, drivers.ErrInvalid
	}
	info, err := os.Stat(spec.Directory)
	if err != nil || !info.IsDir() {
		return nil, drivers.ErrInvalid
	}
	path, err := exec.LookPath(d.binary)
	if err != nil {
		return nil, drivers.ErrExecutableNotFound
	}
	ctx, cancel := context.WithCancel(ctx)
	home, _ := os.UserHomeDir()
	personalDeny, read := readDenyRules(home, spec.Directory)
	// Uploads need Read, and no deny rule of the person may reach the chat's folder.
	filesDir := ""
	if d.edit && read && isDirectory(spec.FilesDir) && !denyBlocksFolder(personalDeny, spec.FilesDir) {
		filesDir = spec.FilesDir
	}
	args := buildArguments(d.edit, model, personalDeny, read,
		launchOptions{persist: spec.Persist, resumeID: spec.SessionID, hooks: spec.Hooks, filesDir: filesDir})
	var policy permissionPolicy
	if d.edit {
		policy = startPolicy(home, spec.Directory)
		setPermissionModeArgument(args, policy.mode)
	}
	if selection.Effort != "" {
		args = append(args, "--effort", selection.Effort)
	}
	if spec.RulesFile != "" {
		args = append(args, "--append-system-prompt-file", spec.RulesFile)
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = spec.Directory
	cmd.Env = subscriptionEnv()
	if spec.PathPrefix != "" {
		cmd.Env = withPathPrefix(cmd.Env, spec.PathPrefix)
	}
	if d.verifySubscription {
		authCtx, stop := context.WithTimeout(ctx, 10*time.Second)
		auth := exec.CommandContext(authCtx, path, "auth", "status")
		auth.Env = cmd.Env
		auth.Dir = spec.Directory
		output, err := auth.Output()
		stop()
		var status struct {
			LoggedIn     bool   `json:"loggedIn"`
			AuthMethod   string `json:"authMethod"`
			Subscription string `json:"subscriptionType"`
			Provider     string `json:"apiProvider"`
		}
		if err != nil || json.Unmarshal(output, &status) != nil || !status.LoggedIn ||
			status.AuthMethod != "claude.ai" || status.Provider != "firstParty" || !paidSubscription(status.Subscription) {
			cancel()
			return nil, drivers.ErrSubscription
		}
	}
	// The official CLI resolves its own sign-in. Do not load or copy tokens.
	cmd.WaitDelay = 2 * time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, drivers.ErrLaunch
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		in.Close()
		return nil, drivers.ErrLaunch
	}
	if err := cmd.Start(); err != nil {
		cancel()
		in.Close()
		out.Close()
		return nil, drivers.ErrLaunch
	}
	s := &conversation{
		ctx: ctx, cancel: cancel, events: make(chan drivers.Event, 128), requests: make(chan action),
		done: make(chan struct{}), output: make(chan wireEvent), write: make(chan any, 16),
		edit: d.edit, directory: spec.Directory, approvalTTL: approvalTTL, hooks: spec.Hooks,
		model: model, effort: selection.Effort, waiters: make(map[string]chan error),
		catalogReady: make(chan struct{}),
		mode:         policy.mode, asksForFiles: policy.asksForFiles,
		filesDir: filesDir,
	}
	if d.verifySubscription {
		// The chat only starts after the CLI confirmed a claude.ai sign-in with
		// Anthropic as its provider (firstParty), so that is where messages go.
		s.provider = providerAnthropic
	}
	go s.read(out)
	go s.writeTo(in)
	go s.run(cmd)
	// Ask for the commands right away so a first message that starts with "/" is recognised.
	_ = s.enqueue(map[string]any{"type": "control_request", "request_id": catalogRequestID, "request": map[string]any{"subtype": "initialize"}})
	return s, nil
}

// providerAnthropic is shown as where messages and attachments are sent.
const providerAnthropic = "Anthropic"

type conversation struct {
	// provider is set only when the sign-in was verified (see Start).
	provider    string
	ctx         context.Context
	cancel      context.CancelFunc
	done        chan struct{}
	events      chan drivers.Event
	requests    chan action
	output      chan wireEvent
	write       chan any
	edit        bool
	directory   string
	approvalTTL time.Duration
	// hooks: the project's local settings are loaded, so a rule saved there applies.
	hooks bool
	// planFile is the plan plan mode wrote last; only the protocol loop uses it.
	planFile string

	// configMu guards what the chat currently uses and the pending
	// confirmations of live changes; the CLI answers them on its output.
	configMu     sync.Mutex
	mode         string
	asksForFiles bool
	// modeBeforePlan is where the person goes back to when a plan is approved.
	modeBeforePlan string
	known          map[string]bool
	// catalogReady closes once the CLI has reported its commands.
	catalogReady chan struct{}
	catalogOnce  sync.Once
	model        string
	effort       string
	// resolved is the model the CLI reports it uses; defaultModel what the
	// "default" alias stands for. defaults caches the configured effort.
	resolved     string
	defaultModel string
	// levels holds, by model value, the effort levels the CLI declared for it
	// (an empty list: the model takes none). A model not in it is unknown.
	levels map[string][]string
	// takesEffort is, by model value and by resolved id, what initialize said
	// about effort support: only a model reported with supportsEffort true has a
	// default effort to show.
	takesEffort map[string]bool
	// aliasOf maps a model value initialize reported to its resolved id.
	aliasOf  map[string]string
	defaults effortCache
	waiters  map[string]chan error
	changes  int
	media    drivers.ImageStore
	// filesDir is the folder uploaded files may come from; empty: the chat takes none.
	filesDir string
}

type action struct {
	answers   map[string]string
	files     []drivers.Attachment
	local     []drivers.LocalFile
	text      string
	requestID string
	decision  drivers.Decision
	interrupt bool
	reply     chan error
}

func (s *conversation) Events() <-chan drivers.Event { return s.events }

func (s *conversation) request(ctx context.Context, a action) error {
	a.reply = make(chan error, 1)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-s.ctx.Done():
		return drivers.ErrClosed
	case s.requests <- a:
	}
	select {
	case err := <-a.reply:
		return err
	case <-s.ctx.Done():
		// A fast process can emit its final result and close immediately
		// after the actor accepted the request. Preserve its acknowledgement.
		select {
		case err := <-a.reply:
			return err
		default:
			return drivers.ErrClosed
		}
	}
}

func (s *conversation) Send(ctx context.Context, msg drivers.Message) error {
	if (strings.TrimSpace(msg.Text) == "" && len(msg.Attachments) == 0 && len(msg.Files) == 0) || len(msg.Text) > maxMessage {
		return drivers.ErrInvalid
	}
	if err := s.checkLocalFiles(msg); err != nil {
		return err
	}
	s.awaitCatalog(ctx, msg.Text)
	if !s.allowedSlash(msg.Text) {
		return drivers.ErrInvalid
	}
	return s.request(ctx, action{text: msg.Text, files: msg.Attachments, local: msg.Files})
}

// AcceptsLocalFiles says whether Read can open the chat's upload folder.
func (s *conversation) AcceptsLocalFiles() bool { return s.filesDir != "" }

func (s *conversation) Decide(ctx context.Context, id string, d drivers.Decision) error {
	if d != drivers.Allow && d != drivers.Deny && !d.Remembers() {
		return drivers.ErrInvalid
	}
	return s.request(ctx, action{requestID: id, decision: d})
}

func (s *conversation) Interrupt(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// Ask the CLI to end the turn and keep the session. The actor stops the
	// process if the CLI does not answer in time.
	return s.request(ctx, action{interrupt: true})
}

func (s *conversation) Close() error {
	s.cancel()
	<-s.done
	return nil
}

// maxLine is the largest wire line the reader keeps. A longer line is
// skipped and reported as a warning instead of ending the session.
// It leaves room for the most pictures a tool result keeps (base64) plus their JSON,
// so a valid picture is not dropped with the rest of its result.
const maxLine = drivers.MaxWireLine + maxImagesResult*maxImageBase64

func (s *conversation) read(out io.ReadCloser) {
	defer close(s.output)
	defer out.Close()
	reader := bufio.NewReaderSize(out, 64<<10)
	for {
		line, tooLong, err := drivers.ReadLine(reader, maxLine)
		if len(line) > 0 || tooLong {
			event := wireEvent{Type: "warning"}
			switch {
			case tooLong:
				event.Subtype = "line_too_large"
			case json.Unmarshal(line, &event) != nil:
				event = wireEvent{Type: "warning", Subtype: "invalid_json"}
			case event.Type == "":
				event = wireEvent{Type: "warning", Subtype: "missing_type"}
			}
			select {
			case <-s.ctx.Done():
				return
			case s.output <- event:
			}
		}
		if err != nil {
			return
		}
	}
}

func (s *conversation) writeTo(in io.WriteCloser) {
	defer in.Close()
	encoder := json.NewEncoder(in)
	for {
		select {
		case <-s.ctx.Done():
			return
		case value := <-s.write:
			if err := encoder.Encode(value); err != nil {
				return
			}
		}
	}
}

func (s *conversation) emit(event drivers.Event) bool {
	select {
	case s.events <- event:
		return true
	default:
		s.cancel()
		return false
	}
}

// emitDelta sends a streaming snapshot without ever ending the session: when the
// channel is more than half full the snapshot is dropped, because the next one
// (or the completed text) replaces it. Control events keep the room.
func (s *conversation) emitDelta(event drivers.Event) bool {
	if len(s.events) > cap(s.events)/2 {
		return true
	}
	select {
	case s.events <- event:
	default:
	}
	return true
}

func (s *conversation) enqueue(value any) error {
	select {
	case <-s.ctx.Done():
		return drivers.ErrClosed
	case s.write <- value:
		return nil
	default:
		s.cancel()
		return drivers.ErrUnavailable
	}
}

func (s *conversation) run(cmd *exec.Cmd) {
	defer close(s.done)
	defer close(s.events)
	state := protocolState{seen: make(map[string]bool)}
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	running := true
	for running {
		select {
		case <-s.ctx.Done():
			if state.turn {
				s.emit(drivers.Event{Type: "turn.cancelled"})
			}
			running = false
		case a := <-s.requests:
			a.reply <- state.handle(s, a)
		case <-ticker.C:
			state.expire(s)
			state.flushDeltas(s)
		case event, ok := <-s.output:
			running = ok && state.decode(s, event)
			if !running && s.ctx.Err() == nil {
				s.emit(drivers.Event{Type: "turn.failed"})
				// The reason goes to the local diagnostic log: names only, no content.
				reason := "process_exited"
				if ok {
					reason = "rejected_event:" + shortName(event.Type) + "/" + shortName(event.Subtype)
				}
				s.emit(drivers.Event{Type: "session.failed", Text: reason})
			}
		}
	}
	s.cancel()
	_ = cmd.Wait()
}

// shortName keeps a protocol label small enough for the log.
func shortName(label string) string {
	if len(label) > 40 || !catalogLabel.MatchString(label) {
		return "?"
	}
	return label
}

var catalogLabel = regexp.MustCompile(`^[A-Za-z0-9_.-]*$`)

var _ drivers.AgentDriver = Driver{}
var _ drivers.Session = (*conversation)(nil)
var _ drivers.ConfigurableSession = (*conversation)(nil)
var _ drivers.DescribedSession = (*conversation)(nil)

// Keep the official sign-in profile while filtering API credential and endpoint overrides.
func subscriptionEnv() []string {
	env := make([]string, 0)
	for _, entry := range drivers.WithoutClaudeSession(os.Environ()) {
		name, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(name) {
		case "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_BASE_URL",
			"OPENAI_API_KEY":
			continue
		}
		env = append(env, entry)
	}
	return env
}

func paidSubscription(name string) bool {
	switch name {
	case "pro", "max", "team", "enterprise":
		return true
	default:
		return false
	}
}
