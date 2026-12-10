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
}

// modelOptions keeps every model the CLI offers; the older ones it keeps behind
// its short list are marked so the panel can label them. "default" is
// left out because the panel already offers not choosing a model.
func modelOptions(reported []wireModel) []drivers.ModelOption {
	var out []drivers.ModelOption
	for _, m := range reported {
		name := strings.TrimSpace(m.Name)
		if m.Value == "default" || !modelValue.MatchString(m.Value) || len(out) == maxModels {
			continue
		}
		if name == "" || len(name) > 64 || !utf8.ValidString(name) {
			name = m.Value
		}
		out = append(out, drivers.ModelOption{ID: m.Value, Name: name, Overflow: m.Overflow})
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
