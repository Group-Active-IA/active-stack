package claude

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const maxModels = 20

var modelValue = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

type wireModel struct {
	Value string `json:"value"`
	Name  string `json:"displayName"`
	// Overflow marks the older models the CLI keeps behind its short list.
	Overflow bool `json:"overflow"`
	// The CLI also says which model an alias stands for and which effort levels it takes.
	Resolved       string   `json:"resolvedModel"`
	Description    string   `json:"description"`
	SupportsEffort *bool    `json:"supportsEffort"`
	EffortLevels   []string `json:"supportedEffortLevels"`
}

// modelLabel is the short name with version the CLI writes before " · " in the
// description ("Opus 5.5 · Best for…"); empty when it does not say it that way.
func modelLabel(description string) string {
	label, _, found := strings.Cut(description, " · ")
	label = strings.TrimSpace(label)
	if !found || label == "" || len(label) > 40 || !utf8.ValidString(label) {
		return ""
	}
	return label
}

// effortLevels keeps the levels the CLI declares for a model, in its order.
func effortLevels(levels []string) []drivers.EffortOption {
	out := []drivers.EffortOption{}
	for _, level := range levels {
		if modelValue.MatchString(level) && len(out) < 8 {
			out = append(out, drivers.EffortOption{ID: level})
		}
	}
	return out
}

// modelOptions keeps every model the CLI offers; the older ones it keeps behind
// its short list are marked so the panel can label them. "default" is
// left out because the panel already offers not choosing a model.
func modelOptions(reported []wireModel) []drivers.ModelOption {
	var out []drivers.ModelOption
	// The account default is not an option of its own: the entry it stands for is
	// marked, so the panel can say what "default" means before a chat exists.
	accountDefault := ""
	for _, m := range reported {
		if m.Value == "default" && modelValue.MatchString(m.Resolved) {
			accountDefault = m.Resolved
		}
	}
	for _, m := range reported {
		m = declaredByTable(m)
		name := strings.TrimSpace(m.Name)
		if m.Value == "default" || !modelValue.MatchString(m.Value) || len(out) == maxModels {
			continue
		}
		if name == "" || len(name) > 64 || !utf8.ValidString(name) {
			name = m.Value
		}
		option := drivers.ModelOption{ID: m.Value, Name: name, Overflow: m.Overflow, Efforts: []drivers.EffortOption{}, Label: modelLabel(m.Description),
			SupportsEffort: m.SupportsEffort}
		if modelValue.MatchString(m.Resolved) {
			option.Resolved = m.Resolved
			option.IsDefault = accountDefault != "" && m.Resolved == accountDefault
		}
		if m.SupportsEffort != nil && *m.SupportsEffort {
			option.Efforts = effortLevels(m.EffortLevels)
			if spec, known := effortForAny(m.Resolved, m.Value); known && spec.supports {
				option.DefaultEffort = spec.def
			}
		}
		out = append(out, option)
	}
	return out
}

// DiscoverModels asks the installed CLI which models it offers, so the panel
// never keeps a list of its own. It sends no message to a model.
func DiscoverModels(ctx context.Context, binary string) ([]drivers.ModelOption, error) {
	path, err := exec.LookPath(binary)
	if err != nil {
		return nil, drivers.ErrExecutableNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--print", "--verbose", "--input-format", "stream-json",
		"--output-format", "stream-json", "--no-session-persistence", "--setting-sources", "user",
		"--settings", `{"disableAllHooks":true}`, "--strict-mcp-config", "--tools", "")
	cmd.Dir = os.TempDir()
	cmd.Env = subscriptionEnv()
	cmd.WaitDelay = 2 * time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, drivers.ErrLaunch
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, drivers.ErrLaunch
	}
	if err := cmd.Start(); err != nil {
		return nil, drivers.ErrLaunch
	}
	defer func() {
		_ = in.Close()
		cancel()
		_ = cmd.Wait()
	}()
	request := map[string]any{"type": "control_request", "request_id": catalogRequestID, "request": map[string]any{"subtype": "initialize"}}
	if err := json.NewEncoder(in).Encode(request); err != nil {
		return nil, drivers.ErrProtocol
	}
	reader := bufio.NewReaderSize(out, 64<<10)
	for {
		line, _, err := drivers.ReadLine(reader, maxLine)
		var event wireEvent
		if json.Unmarshal(line, &event) == nil && event.Type == "control_response" && event.Response.RequestID == catalogRequestID {
			if models := modelOptions(event.Response.Body.Models); len(models) != 0 {
				return models, nil
			}
			return nil, errors.New("the CLI reported no models")
		}
		if err != nil {
			return nil, drivers.ErrProtocol
		}
	}
}
