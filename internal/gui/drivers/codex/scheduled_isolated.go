package codex

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/pelletier/go-toml/v2"
)

const isolatedScheduledProfile = "active-stack-scheduled"
const isolatedFixtureProvider = "active_stack_test_only"

var isolatedDisabledFeatures = []string{
	"apps", "hooks", "plugins", "remote_plugin", "recommended_plugins", "shell_snapshot", "shell_tool",
	"multi_agent", "multi_agent_v2", "goals", "memories", "skill_mcp_dependency_install",
}

// IsolatedScheduledSession owns one disposable App Server and at most one
// ephemeral turn. It never falls back to the interactive Codex profile.
type IsolatedScheduledSession struct {
	rpc         *conversation
	project     *os.Root
	profile     *os.Root
	scratch     string
	config      string
	configSum   [sha256.Size]byte
	fixture     bool
	interrupted context.Context
	intervene   context.CancelFunc

	mu        sync.Mutex
	thread    string
	turn      string
	attempted bool
	signingIn bool
	signedIn  bool
	loginID   string
	logins    chan isolatedLoginResult
	ended     chan struct{}
	closed    bool
	stopOnce  sync.Once
}

// OpenIsolatedScheduled is deliberately separate from ordinary chat.
// A caller must explicitly authenticate this one disposable session.
func (d Driver) OpenIsolatedScheduled(ctx context.Context, directory string) (*IsolatedScheduledSession, error) {
	return d.openIsolatedScheduled(ctx, directory, nil)
}

func (d Driver) openIsolatedScheduled(ctx context.Context, directory string, fixtureProvider *url.URL) (*IsolatedScheduledSession, error) {
	if runtime.GOOS != "darwin" {
		return nil, drivers.ErrUnsupported
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !validIsolatedDirectory(directory) || !isolatedMachineConfigAbsent() || !isolatedProjectConfigAbsent(directory) {
		return nil, drivers.ErrSessionPolicy
	}
	path, err := exec.LookPath(d.binary)
	if err != nil || !filepath.IsAbs(path) {
		return nil, drivers.ErrExecutableNotFound
	}
	project, err := os.OpenRoot(directory)
	if err != nil {
		return nil, drivers.ErrSessionPolicy
	}
	keep := false
	defer func() {
		if !keep {
			project.Close()
		}
	}()
	scratch, err := os.MkdirTemp("", "active-stack-scheduled-")
	if err != nil {
		return nil, drivers.ErrLaunch
	}
	defer func(path string) {
		if !keep {
			_ = os.RemoveAll(path)
		}
	}(scratch)
	scratch, err = filepath.EvalSymlinks(scratch)
	if err != nil || !validIsolatedDirectory(scratch) || pathWithin(directory, scratch) || pathWithin(scratch, directory) {
		return nil, drivers.ErrSessionPolicy
	}
	config, env, sum, err := writeIsolatedConfiguration(scratch, directory, fixtureProvider)
	if err != nil {
		return nil, err
	}
	profile, err := os.OpenRoot(filepath.Dir(config))
	if err != nil {
		return nil, drivers.ErrLaunch
	}
	defer func() {
		if !keep {
			_ = profile.Close()
		}
	}()
	handle, err := launchIsolatedScheduled(ctx, path, project, scratch, config, env)
	if err != nil {
		return nil, err
	}
	handle.profile, handle.configSum = profile, sum
	handle.fixture = fixtureProvider != nil
	keep = true
	startup, stop := context.WithTimeout(ctx, 12*time.Second)
	defer stop()
	if err := handle.prepare(startup); err != nil {
		// Startup failure can occur after App Server launched. Preserve the
		// handle so a caller can prove teardown rather than assuming it.
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		if closeErr := handle.Close(cleanup); closeErr != nil {
			return handle, errors.Join(err, closeErr)
		}
		return nil, err
	}
	return handle, nil
}

func validIsolatedDirectory(path string) bool {
	if !filepath.IsAbs(path) || path == string(filepath.Separator) || strings.ContainsAny(path, "*?[]{}\\") {
		return false
	}
	physical, err := filepath.EvalSymlinks(path)
	return err == nil && physical == path
}

func pathWithin(root, candidate string) bool {
	relative, err := filepath.Rel(root, candidate)
	return err == nil && filepath.IsLocal(relative)
}

func isolatedProjectConfigAbsent(directory string) bool {
	return isolatedProjectConfigAbsentWith(directory, os.Lstat)
}

// The ancestor walk reaches the filesystem root. Tests replace lstat so the
// machine that runs them cannot change the result.
func isolatedProjectConfigAbsentWith(directory string, lstat func(string) (os.FileInfo, error)) bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	home, err = filepath.EvalSymlinks(home)
	if err != nil || !filepath.IsAbs(home) || home == filepath.Dir(home) || directory == home {
		return false
	}
	for current := directory; ; current = filepath.Dir(current) {
		if current == home {
			// The isolated App Server receives a private HOME and CODEX_HOME.
			// This ancestor is the account's home, outside the selected project.
			continue
		}
		// A project configuration may contain an MCP command or secrets.
		// Refuse its presence instead of loading or inspecting its contents.
		if info, err := lstat(filepath.Join(current, ".codex")); (err == nil && !info.IsDir()) ||
			(err != nil && !os.IsNotExist(err)) {
			return false
		}
		for _, name := range []string{".codex/config.toml", ".codex/rules", ".codex/hooks.json", ".codex/skills", ".agents/skills"} {
			if _, err := lstat(filepath.Join(current, filepath.FromSlash(name))); !os.IsNotExist(err) {
				return false
			}
		}
		if current == filepath.Dir(current) {
			return true
		}
	}
}

func writeIsolatedConfiguration(scratch, directory string, fixtureProvider *url.URL) (string, []string, [sha256.Size]byte, error) {
	paths := make(map[string]string)
	for _, name := range []string{"home", "codex", "work", "temp", "config", "state", "cache", "data"} {
		path := filepath.Join(scratch, name)
		if err := os.Mkdir(path, 0700); err != nil {
			return "", nil, [sha256.Size]byte{}, drivers.ErrLaunch
		}
		paths[name] = path
	}
	features := make(map[string]bool, len(isolatedDisabledFeatures))
	for _, feature := range isolatedDisabledFeatures {
		features[feature] = false
	}
	config := map[string]any{
		"default_permissions": isolatedScheduledProfile, "approval_policy": "never", "web_search": "disabled",
		"cli_auth_credentials_store": "file", "mcp_oauth_credentials_store": "file",
		"project_doc_max_bytes": 0, "project_doc_fallback_filenames": []string{},
		"check_for_update_on_startup": false, "allow_login_shell": false,
		"include_apps_instructions": false, "include_collaboration_mode_instructions": false,
		"history": map[string]string{"persistence": "none"}, "features": features, "mcp_servers": map[string]any{},
		"projects": map[string]any{directory: map[string]string{"trust_level": "untrusted"}},
		"permissions": map[string]any{
			isolatedScheduledProfile: map[string]any{
				"filesystem": map[string]string{":minimal": "read", directory: "write"},
				"network":    map[string]bool{"enabled": false},
			},
		},
	}

	serverPath := diagnosticCommandPath
	if node, err := exec.LookPath("node"); err == nil && filepath.IsAbs(node) {
		serverPath = filepath.Dir(node) + string(os.PathListSeparator) + serverPath
	}
	env := []string{
		"HOME=" + paths["home"], "CODEX_HOME=" + paths["codex"], "TMPDIR=" + paths["temp"],
		"XDG_CONFIG_HOME=" + paths["config"], "XDG_STATE_HOME=" + paths["state"],
		"XDG_CACHE_HOME=" + paths["cache"], "XDG_DATA_HOME=" + paths["data"],
		"PATH=" + serverPath, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull,
	}
	if fixtureProvider != nil {
		if fixtureProvider.Scheme != "http" || fixtureProvider.Hostname() != "127.0.0.1" ||
			fixtureProvider.Port() == "" || fixtureProvider.Path != "/v1" || fixtureProvider.User != nil ||
			fixtureProvider.RawQuery != "" || fixtureProvider.Fragment != "" {
			return "", nil, [sha256.Size]byte{}, drivers.ErrInvalid
		}
		config["model_provider"], config["model"] = isolatedFixtureProvider, "gpt-5.4"
		config["model_providers"] = map[string]any{isolatedFixtureProvider: map[string]any{
			"name": "Isolated test fixture", "wire_api": "responses", "base_url": fixtureProvider.String(),
			"env_key": "ACTIVE_STACK_SYNTHETIC_PROVIDER_TOKEN", "request_max_retries": 0, "stream_max_retries": 0,
		}}
		env = append(env, "ACTIVE_STACK_SYNTHETIC_PROVIDER_TOKEN=synthetic-fixture-only")
	}
	bytes, err := toml.Marshal(config)
	path := filepath.Join(paths["codex"], "config.toml")
	if err != nil || os.WriteFile(path, bytes, 0600) != nil {
		return "", nil, [sha256.Size]byte{}, drivers.ErrLaunch
	}
	return path, env, sha256.Sum256(bytes), nil
}

func launchIsolatedScheduled(ctx context.Context, path string, project *os.Root, scratch, config string, env []string) (*IsolatedScheduledSession, error) {
	procCtx, stop := context.WithCancel(ctx)
	proc := exec.CommandContext(procCtx, path, "app-server", "--listen", "stdio://", "--strict-config")
	proc.Dir, proc.Env, proc.WaitDelay = filepath.Join(scratch, "work"), env, 2*time.Second
	isolateScheduledProcess(proc)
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
		stdout.Close()
		stdin.Close()
		stop()
		return nil, drivers.ErrLaunch
	}
	interrupted, intervene := context.WithCancel(context.Background())
	s := &IsolatedScheduledSession{
		rpc: &conversation{ctx: procCtx, stop: stop, process: proc, dir: project.Name(),
			events: make(chan drivers.Event, 4), done: make(chan struct{}), send: make(chan any, 8), waiting: make(map[int64]pendingRPC)},
		project: project, scratch: scratch, config: config, interrupted: interrupted, intervene: intervene, ended: make(chan struct{}),
		logins: make(chan isolatedLoginResult, 1),
	}
	go s.rpc.writeTo(stdin)
	go s.readIsolated(stdout)
	return s, nil
}

type isolatedThreadPolicy struct {
	Cwd                     string
	ModelProvider           string
	ApprovalPolicy          string
	RuntimeWorkspaceRoots   []string
	InstructionSources      []string
	ActivePermissionProfile struct {
		ID      string
		Extends *string
	}
	Sandbox struct {
		Type                string
		NetworkAccess       *bool
		WritableRoots       []string
		ExcludeTmpdirEnvVar *bool
		ExcludeSlashTmp     *bool
	}
	Thread struct{ ID, Cwd string }
}

func (p isolatedThreadPolicy) valid(directory string) bool {
	return p.Thread.ID != "" && p.Cwd == directory && p.Thread.Cwd == directory &&
		p.ApprovalPolicy == "never" && p.ActivePermissionProfile.ID == isolatedScheduledProfile && p.ActivePermissionProfile.Extends == nil &&
		slices.Equal(p.RuntimeWorkspaceRoots, []string{directory}) && len(p.InstructionSources) == 0 &&
		p.Sandbox.NetworkAccess != nil && !*p.Sandbox.NetworkAccess && p.validLegacySandbox(directory)
}

func (p isolatedThreadPolicy) validLegacySandbox(directory string) bool {
	if p.Sandbox.Type == "readOnly" {
		return len(p.Sandbox.WritableRoots) == 0
	}
	return p.Sandbox.Type == "workspaceWrite" &&
		(len(p.Sandbox.WritableRoots) == 0 || slices.Equal(p.Sandbox.WritableRoots, []string{directory})) &&
		p.Sandbox.ExcludeTmpdirEnvVar != nil && *p.Sandbox.ExcludeTmpdirEnvVar &&
		p.Sandbox.ExcludeSlashTmp != nil && *p.Sandbox.ExcludeSlashTmp
}

func (s *IsolatedScheduledSession) prepare(ctx context.Context) error {
	if err := s.rpc.initialize(ctx, false); err != nil {
		return err
	}
	return s.verifySources(ctx)
}

func (s *IsolatedScheduledSession) startThread(ctx context.Context) (string, error) {
	var p isolatedThreadPolicy
	provider := "openai"
	if s.fixture {
		provider = isolatedFixtureProvider
	}
	if err := s.rpc.request(ctx, "thread/start", map[string]any{
		"cwd": s.project.Name(), "runtimeWorkspaceRoots": []string{s.project.Name()}, "ephemeral": true, "approvalPolicy": "never",
	}, &p); err != nil || !p.valid(s.project.Name()) || p.ModelProvider != provider {
		return "", drivers.ErrSessionPolicy
	}
	s.mu.Lock()
	s.thread = p.Thread.ID
	s.mu.Unlock()
	return p.Thread.ID, nil
}

func (s *IsolatedScheduledSession) scopeValid() bool {
	path := s.project.Name()
	if s.interrupted.Err() != nil || !validIsolatedDirectory(path) ||
		!isolatedMachineConfigAbsent() || !isolatedProjectConfigAbsent(path) {
		return false
	}
	anchored, err := s.project.Stat(".")
	current, statErr := os.Lstat(path)
	if err != nil || statErr != nil || !os.SameFile(anchored, current) {
		return false
	}
	return s.privateConfigUnchanged()
}

func (s *IsolatedScheduledSession) privateConfigUnchanged() bool {
	anchored, err := s.profile.Stat(".")
	current, statErr := os.Lstat(s.profile.Name())
	if err != nil || statErr != nil || !os.SameFile(anchored, current) {
		return false
	}
	const maxPrivateConfig = 32 << 10
	info, err := s.profile.Lstat("config.toml")
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxPrivateConfig {
		return false
	}
	file, err := s.profile.Open("config.toml")
	if err != nil {
		return false
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return false
	}
	config, err := io.ReadAll(io.LimitReader(file, maxPrivateConfig+1))
	return err == nil && len(config) <= maxPrivateConfig && sha256.Sum256(config) == s.configSum
}

func (s *IsolatedScheduledSession) Events() <-chan drivers.Event { return s.rpc.events }

func (s *IsolatedScheduledSession) Start(ctx context.Context, admit func() (string, error)) error {
	if admit == nil {
		return drivers.ErrInvalid
	}
	s.mu.Lock()
	if s.attempted || s.closed || s.signingIn {
		s.mu.Unlock()
		return drivers.ErrClosed
	}
	if !s.fixture && !s.signedIn {
		s.mu.Unlock()
		return drivers.ErrSubscription
	}
	s.attempted = true
	s.mu.Unlock()

	rpcCtx, cancel := context.WithCancel(ctx)
	release := context.AfterFunc(s.interrupted, cancel)
	defer release()
	defer cancel()
	if err := s.verifySources(rpcCtx); err != nil {
		return err
	}
	if !s.fixture {
		if err := s.rpc.requireChatGPTAccount(rpcCtx); err != nil {
			return err
		}
	}
	thread, err := s.startThread(rpcCtx)
	if err != nil {
		return err
	}
	if err := s.verifyProbes(rpcCtx); err != nil {
		return err
	}
	prompt, err := admit()
	if err != nil {
		return err
	}
	if rpcCtx.Err() != nil || !s.scopeValid() || len(prompt) > 16<<10 || strings.TrimSpace(prompt) == "" {
		return drivers.ErrSessionPolicy
	}
	var response struct{ Turn struct{ ID string } }
	if err := s.rpc.request(rpcCtx, "turn/start", map[string]any{
		"threadId": thread, "input": []any{map[string]any{"type": "text", "text": prompt, "text_elements": []any{}}},
	}, &response); err != nil {
		return err
	}
	if response.Turn.ID == "" || !s.identifyTurn(thread, response.Turn.ID) {
		return drivers.ErrProtocol
	}
	return nil
}

func (s *IsolatedScheduledSession) identifyTurn(thread, turn string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || !s.attempted || s.thread != thread || turn == "" || (s.turn != "" && s.turn != turn) {
		return false
	}
	s.turn = turn
	return true
}

func (s *IsolatedScheduledSession) readIsolated(input io.ReadCloser) {
	defer close(s.rpc.done)
	defer close(s.rpc.events)
	defer s.intervene()
	reader := bufio.NewReaderSize(input, 64<<10)
	for {
		line, oversized, err := readCodexWireLine(reader)
		if len(line) != 0 || oversized {
			var msg rpcMessage
			switch {
			case oversized || len(line) > drivers.MaxWireLine || json.Unmarshal(line, &msg) != nil:
				s.requestIntervention()
			case msg.Method == "":
				s.rpc.receive(msg) // A reply only. No server request reaches the normal request handler.
			default:
				s.isolatedNotification(msg)
			}
		}
		if err != nil {
			break
		}
	}
	_ = input.Close()
	s.rpc.stop()
	_ = s.rpc.process.Wait()
}

func (s *IsolatedScheduledSession) requestIntervention() {
	if s.interrupted.Err() == nil {
		s.intervene()
		s.rpc.events <- drivers.Event{Type: "approval.requested"}
	}
}

func (s *IsolatedScheduledSession) isolatedNotification(msg rpcMessage) {
	var n notification
	if len(msg.ID) != 0 {
		if json.Unmarshal(msg.Params, &n) == nil {
			s.identifyTurn(n.ThreadID, n.TurnID)
		}
		s.requestIntervention()
		return
	}
	switch msg.Method {
	case "account/login/completed":
		var result isolatedLoginResult
		if json.Unmarshal(msg.Params, &result) == nil && result.LoginID != "" {
			s.acceptLoginResult(result)
		}
	case mcpStartupStatusMethod:
		s.requestIntervention()
	case "turn/started", "turn/completed":
		if json.Unmarshal(msg.Params, &n) != nil || !s.identifyTurn(n.ThreadID, n.Turn.ID) {
			s.requestIntervention()
			return
		}
		if msg.Method == "turn/completed" {
			select {
			case <-s.ended:
				return
			default:
				close(s.ended)
			}
			kind := "turn.failed"
			if n.Turn.Status == "completed" {
				kind = "turn.completed"
			} else if n.Turn.Status == "interrupted" {
				kind = "turn.cancelled"
			}
			s.rpc.events <- drivers.Event{Type: kind}
		}
	}
}

func (s *IsolatedScheduledSession) Interrupt(ctx context.Context) error {
	s.mu.Lock()
	thread, turn := s.thread, s.turn
	s.mu.Unlock()
	select {
	case <-s.ended:
		return nil
	default:
	}
	if thread == "" || turn == "" {
		return drivers.ErrUnavailable
	}
	if err := s.rpc.request(ctx, "turn/interrupt", map[string]string{"threadId": thread, "turnId": turn}, nil); err != nil {
		return err
	}
	select {
	case <-s.ended:
		return nil
	case <-s.rpc.done:
		return drivers.ErrUnavailable
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close confirms the App Server was reaped and its process group has ceased.
func (s *IsolatedScheduledSession) Close(ctx context.Context) error {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	s.rpc.stop()
	select {
	case <-s.rpc.done:
	case <-ctx.Done():
		return ctx.Err()
	}
	if !isolatedProcessGroupGone(s.rpc.process) {
		return drivers.ErrUnavailable
	}
	s.stopOnce.Do(func() {
		_ = s.project.Close()
		_ = s.profile.Close()
		_ = os.RemoveAll(s.scratch)
	})
	return nil
}
