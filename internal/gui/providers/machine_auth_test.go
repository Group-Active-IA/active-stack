package providers

import "testing"

func codexSessionStatus(output []byte, code int) MachineSession {
	matcher := newCodexStatusOutput()
	// Exercise both aligned and split subprocess writes.
	n := len(output) / 2
	_, _ = matcher.Write(output[:n])
	_, _ = matcher.Write(output[n:])
	return matcher.session(code)
}

func TestStatusClassifiersOnlyTrustRecognizedEvidence(t *testing.T) {
	cases := []struct {
		name   string
		probe  func([]byte, int) MachineSession
		output string
		code   int
		want   MachineSession
	}{
		{"Claude active session", claudeSessionStatus, `{"loggedIn":true,"authMethod":"claude.ai","configDirectory":"/private/x"}`, 0, SessionStarted},
		{"Claude no session", claudeSessionStatus, `{"loggedIn":false,"authMethod":"none"}`, 1, SessionNotStarted},
		{"Claude uses key", claudeSessionStatus, `{"loggedIn":true,"authMethod":"api_key"}`, 0, SessionUnknown},
		{"Claude status is invalid", claudeSessionStatus, `{"authMethod":"none"}`, 1, SessionUnknown},
		{"Codex active session", codexSessionStatus, "Logged in using ChatGPT\n", 0, SessionStarted},
		{"Codex no session", codexSessionStatus, "Not logged in\n", 1, SessionNotStarted},
		{"Codex error", codexSessionStatus, "Error checking login status", 1, SessionUnknown},
		{"Codex key configured", codexSessionStatus, "API key configured", 0, SessionUnknown},
		{"Codex exit conflicts", codexSessionStatus, "Logged in using ChatGPT", 1, SessionUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.probe([]byte(tc.output), tc.code); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestStatusOutputIsBounded(t *testing.T) {
	var out limitedStatusOutput
	const limit = 8 * 1024
	if n, err := out.Write(make([]byte, 2*limit)); err != nil || n != 2*limit || !out.truncated || out.Len() != limit {
		t.Fatalf("bounded output: written=%d size=%d truncated=%t err=%v", n, out.Len(), out.truncated, err)
	}
}

// OpenCode can work with keys that `auth list` does not count, so the only
// answers are "configured" and "unknown".
func TestOpenCodeProviderStatus(t *testing.T) {
	cases := []struct {
		name, output string
		code         int
		want         MachineSession
	}{
		{"one credential", "\x1b[90m└\x1b[39m  1 credentials\n", 0, SessionConfigured},
		{"several", "└  12 credentials\n└  1 environment variable\n", 0, SessionConfigured},
		{"none", "└  0 credentials\n", 0, SessionUnknown},
		{"failed", "└  3 credentials\n", 1, SessionUnknown},
		{"unknown format", "Anthropic sk-secret\n", 0, SessionUnknown},
	}
	for _, tc := range cases {
		if got := openCodeProviderStatus([]byte(tc.output), tc.code); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
