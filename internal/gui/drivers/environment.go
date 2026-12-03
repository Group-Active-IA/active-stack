package drivers

import "strings"

// WithoutClaudeSession removes CLI session markers and per-invocation settings
// inherited when the panel itself was launched from Claude Code.
func WithoutClaudeSession(env []string) []string {
	out := make([]string, 0, len(env))
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		key = strings.ToUpper(key)
		if key != "CLAUDECODE" && !strings.HasPrefix(key, "CLAUDE_CODE_") {
			out = append(out, entry)
		}
	}
	return out
}
