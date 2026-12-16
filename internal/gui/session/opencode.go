package session

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers/acp"
	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
)

const (
	openCodeAgentID      = "opencode"
	openCodeListLimit    = 200
	openCodeOutputLimit  = 1 << 20
	openCodeTimeout      = 20 * time.Second
	openCodeCatalogTTL   = time.Minute
	openCodeParallelRead = 4
)

var (
	openCodeSessionPattern = regexp.MustCompile(`^ses_[A-Za-z0-9]{10,64}$`)
	openCodeModelPattern   = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_./:@-]+$`)
	openCodeAgentPattern   = regexp.MustCompile(`^([A-Za-z0-9_][A-Za-z0-9_./-]{0,63}) \((primary|all)\)$`)
)

// OpenCodeConversation is one saved conversation of the project.
type OpenCodeConversation struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Updated   int64  `json:"updated"`
	directory string
}

type openCodeCatalog struct {
	Models []string `json:"models"`
	Agents []string `json:"agents"`
}

type openCodeCache struct {
	sync.Mutex
	entries map[string]openCodeCached
}

type openCodeCached struct {
	at      time.Time
	catalog openCodeCatalog
}

// The CLI gets the runtime and configuration paths it needs, never the panel's
// API credentials.
var openCodeEnvNames = []string{
	"HOME", "USERPROFILE", "PATH", "PATHEXT", "SystemRoot", "WINDIR", "ComSpec",
	"APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME",
	"XDG_CACHE_HOME", "TMP", "TEMP", "TMPDIR",
}

type cappedBuffer struct{ bytes.Buffer }

func (b *cappedBuffer) Write(data []byte) (int, error) {
	if b.Len()+len(data) > openCodeOutputLimit {
		return 0, errors.New("output too large")
	}
	return b.Buffer.Write(data)
}

func runOpenCodeCLI(binary string) func(context.Context, string, ...string) ([]byte, error) {
	return func(ctx context.Context, dir string, args ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(ctx, openCodeTimeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, binary, args...)
		cmd.Dir = dir
		cmd.Env = []string{}
		for _, name := range openCodeEnvNames {
			if value, found := os.LookupEnv(name); found {
				cmd.Env = append(cmd.Env, name+"="+value)
			}
		}
		var out cappedBuffer
		cmd.Stdout = &out
		cmd.WaitDelay = time.Second
		if err := cmd.Run(); err != nil {
			return nil, err
		}
		return out.Bytes(), nil
	}
}

// ConfigureOpenCodeTerminals reads models, agents and conversations from the
// installed CLI and creates the conversation a terminal opens.
func (m *Manager) ConfigureOpenCodeTerminals() {
	program, ok := m.programs[openCodeAgentID]
	if !ok {
		return
	}
	m.openCodeRun = runOpenCodeCLI(program.Bin)
	driver := acp.NewOpenCodeAt(program.Bin)
	m.openCodeConversation = driver.NewConversation
}

// warmOpenCodeModels reads the catalog in the background the first time the
// sessions of a project are asked for, so preferences can offer the models.
// Nothing runs just because the panel started.
func (m *Manager) warmOpenCodeModels(dir string) {
	if m.openCodeRun == nil || !m.openCodeWarmed.CompareAndSwap(false, true) {
		return
	}
	go m.openCodeCatalogFor(context.Background(), dir)
}

// openCodeCatalogFor lists the models and the visible primary agents for dir.
// A CLI that fails leaves the list empty: the terminal still opens with
// OpenCode's own defaults.
func (m *Manager) openCodeCatalogFor(ctx context.Context, dir string) openCodeCatalog {
	m.openCodeCatalogs.Lock()
	defer m.openCodeCatalogs.Unlock()
	if cached, ok := m.openCodeCatalogs.entries[dir]; ok && time.Since(cached.at) < openCodeCatalogTTL {
		return cached.catalog
	}
	catalog := openCodeCatalog{Models: []string{}, Agents: []string{}}
	if m.openCodeRun == nil {
		return catalog
	}
	if out, err := m.openCodeRun(ctx, dir, "models"); err == nil {
		for line := range strings.Lines(string(out)) {
			if line = strings.TrimSpace(line); openCodeModelPattern.MatchString(line) {
				catalog.Models = append(catalog.Models, line)
			}
		}
	}
	catalog.Agents = append(catalog.Agents, m.visibleOpenCodeAgents(ctx, dir)...)
	if len(catalog.Models) == 0 {
		return catalog // try again next time
	}
	preferences.ReportModels(openCodeAgentID, catalog.Models, nil)
	if m.openCodeCatalogs.entries == nil {
		m.openCodeCatalogs.entries = make(map[string]openCodeCached)
	}
	m.openCodeCatalogs.entries[dir] = openCodeCached{time.Now(), catalog}
	return catalog
}

// `agent list` does not mark hidden agents, so each primary one is inspected.
// One that cannot be inspected is not offered.
func (m *Manager) visibleOpenCodeAgents(ctx context.Context, dir string) []string {
	out, err := m.openCodeRun(ctx, dir, "agent", "list")
	if err != nil {
		return nil
	}
	var names []string
	for line := range strings.Lines(string(out)) {
		if match := openCodeAgentPattern.FindStringSubmatch(strings.TrimRight(line, "\r\n")); match != nil {
			names = append(names, match[1])
		}
	}
	visible := make([]bool, len(names))
	slots := make(chan struct{}, openCodeParallelRead)
	var wait sync.WaitGroup
	for i, name := range names {
		wait.Add(1)
		slots <- struct{}{}
		go func() {
			defer wait.Done()
			defer func() { <-slots }()
			raw, err := m.openCodeRun(ctx, dir, "debug", "agent", name)
			var agent struct {
				Name   string `json:"name"`
				Hidden bool   `json:"hidden"`
			}
			visible[i] = err == nil && json.Unmarshal(raw, &agent) == nil && agent.Name == name && !agent.Hidden
		}()
	}
	wait.Wait()
	shown := []string{}
	for i, name := range names {
		if visible[i] {
			shown = append(shown, name)
		}
	}
	return shown
}

// openCodeConversations lists the saved conversations whose folder belongs to
// the project. truncated says the CLI returned as many as were asked for.
func (m *Manager) openCodeConversations(ctx context.Context, root string) ([]OpenCodeConversation, bool, error) {
	if m.openCodeRun == nil {
		return nil, false, ErrUnavailable
	}
	out, err := m.openCodeRun(ctx, root, "session", "list", "--format", "json", "-n", strconv.Itoa(openCodeListLimit))
	if err != nil {
		return nil, false, ErrUnavailable
	}
	var rows []struct {
		ID        string `json:"id"`
		Title     string `json:"title"`
		Directory string `json:"directory"`
		Updated   int64  `json:"updated"`
	}
	// An empty store prints nothing.
	if len(bytes.TrimSpace(out)) != 0 && json.Unmarshal(out, &rows) != nil {
		return nil, false, ErrUnavailable
	}
	list := []OpenCodeConversation{}
	for _, row := range rows {
		if openCodeSessionPattern.MatchString(row.ID) && insideDirectory(root, row.Directory) {
			list = append(list, OpenCodeConversation{ID: row.ID, Title: row.Title, Updated: row.Updated, directory: row.Directory})
		}
	}
	return list, len(rows) >= openCodeListLimit, nil
}

// insideDirectory says whether dir exists and is root or a folder under it,
// after resolving links.
func insideDirectory(root, dir string) bool {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return false
	}
	relative, err := filepath.Rel(realRoot, realDir)
	return err == nil && filepath.IsLocal(relative)
}

func (m *Manager) validOpenCodeProfile(ctx context.Context, root, agent, profile string) bool {
	return profile == "" || (agent == openCodeAgentID && slices.Contains(m.openCodeCatalogFor(ctx, root).Agents, profile))
}
