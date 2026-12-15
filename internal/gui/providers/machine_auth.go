package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"regexp"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/model"
)

type MachineSession string

const (
	SessionStarted       MachineSession = "started"
	SessionNotStarted    MachineSession = "not_started"
	SessionNotApplicable MachineSession = "not_applicable"
	SessionUnknown       MachineSession = "unknown"
	// SessionConfigured: a provider has credentials; not the same as signed in.
	SessionConfigured MachineSession = "configured"
)

type MachineConfiguration string

const (
	ConfigurationManaged   MachineConfiguration = "managed"
	ConfigurationUnmanaged MachineConfiguration = "unmanaged"
	ConfigurationUnknown   MachineConfiguration = "unknown"
)

const (
	statusTimeout = 2 * time.Second
	// OpenCode takes noticeably longer than the other two to start.
	openCodeStatusTimeout = 8 * time.Second
)

// Probe only official status commands. Launchers for other agents have no
// supported, read-only session check here.
func probeSession(home string, id model.Agent) MachineSession {
	if home == "" {
		return SessionUnknown
	}
	switch id {
	case model.AgentClaude:
		var salida limitedStatusOutput
		code := runMachineStatus(home, &salida, io.Discard, "claude", "auth", "status")
		if salida.truncated {
			return SessionUnknown
		}
		return claudeSessionStatus(salida.Bytes(), code)
	case model.AgentCodex:
		salida := newCodexStatusOutput()
		code := runMachineStatus(home, &salida, &salida, "codex", "login", "status")
		return salida.session(code)
	case model.AgentOpenCode:
		var salida limitedStatusOutput
		code := runMachineStatusFor(openCodeStatusTimeout, home, &salida, io.Discard, "opencode", "auth", "list")
		if salida.truncated {
			return SessionUnknown
		}
		return openCodeProviderStatus(salida.Bytes(), code)
	default:
		return SessionUnknown
	}
}

// Status probes never receive API credentials from the panel's environment.
// The official CLI resolves its own existing account. These variables supply
// the executable/OS runtime and legitimate provider configuration paths.
var statusEnvNames = []string{
	"HOME", "USERPROFILE", "PATH", "PATHEXT", "SystemRoot", "WINDIR",
	"APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME",
	"CODEX_HOME", "CLAUDE_CONFIG_DIR", "TMP", "TEMP", "TMPDIR",
}

func runMachineStatus(home string, stdout, stderr io.Writer, program string, args ...string) int {
	return runMachineStatusFor(statusTimeout, home, stdout, stderr, program, args...)
}

func runMachineStatusFor(timeout time.Duration, home string, stdout, stderr io.Writer, program string, args ...string) int {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = home
	cmd.Env = make([]string, 0, len(statusEnvNames))
	for _, name := range statusEnvNames {
		if value, found := os.LookupEnv(name); found {
			cmd.Env = append(cmd.Env, name+"="+value)
		}
	}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.WaitDelay = 100 * time.Millisecond
	err := cmd.Run()
	if ctx.Err() != nil {
		return -1
	}
	if err == nil {
		return 0
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}
	return -1
}

// Limit output even when a broken executable ignores the status arguments.
// The bytes stay inside the probe and are neither logged nor returned by HTTP.
type limitedStatusOutput struct {
	bytes.Buffer
	truncated bool
}

func (o *limitedStatusOutput) Write(data []byte) (int, error) {
	const limit = 8 * 1024
	size := min(len(data), limit-o.Len())
	_, _ = o.Buffer.Write(data[:size])
	o.truncated = o.truncated || size != len(data)
	return len(data), nil
}

func claudeSessionStatus(output []byte, code int) MachineSession {
	var status struct {
		LoggedIn   *bool  `json:"loggedIn"`
		AuthMethod string `json:"authMethod"`
	}
	if json.Unmarshal(output, &status) != nil || status.LoggedIn == nil {
		return SessionUnknown
	}
	switch {
	case code == 0 && *status.LoggedIn && status.AuthMethod == "claude.ai":
		return SessionStarted
	case code == 1 && !*status.LoggedIn && status.AuthMethod == "none":
		return SessionNotStarted
	default:
		return SessionUnknown
	}
}

// Only the count is read: the listing names providers. `auth list` does not see
// keys written in opencode.json and some models need none, so zero credentials
// means unknown, never "no provider".
var openCodeCredentials = regexp.MustCompile(`\b[1-9][0-9]* credentials?\b`)

func openCodeProviderStatus(output []byte, code int) MachineSession {
	if code == 0 && openCodeCredentials.Match(output) {
		return SessionConfigured
	}
	return SessionUnknown
}

// Codex can print part of a configured API key. Compare only against known
// session messages as the bytes arrive so no subprocess output is retained.
type codexStatusOutput struct {
	pos      int
	possible [6]bool
}

var codexStatusLines = [...]string{
	"Logged in using ChatGPT", "Logged in using ChatGPT\n", "Logged in using ChatGPT\r\n",
	"Not logged in", "Not logged in\n", "Not logged in\r\n",
}

func newCodexStatusOutput() codexStatusOutput {
	return codexStatusOutput{possible: [6]bool{true, true, true, true, true, true}}
}

func (s *codexStatusOutput) Write(data []byte) (int, error) {
	for _, b := range data {
		for i, candidate := range codexStatusLines {
			s.possible[i] = s.possible[i] && s.pos < len(candidate) && b == candidate[s.pos]
		}
		s.pos++
	}
	return len(data), nil
}

func (s *codexStatusOutput) session(code int) MachineSession {
	for i, candidate := range codexStatusLines {
		if !s.possible[i] || s.pos != len(candidate) {
			continue
		}
		if code == 0 && i < 3 {
			return SessionStarted
		}
		if code == 1 && i >= 3 {
			return SessionNotStarted
		}
	}
	return SessionUnknown
}
