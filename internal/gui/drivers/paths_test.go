package drivers

import "testing"

func TestProtectedPaths(t *testing.T) {
	cases := []struct {
		path              string
		forbidden, review bool
	}{
		{"src/main.go", false, false},
		{"docs/env.md", false, false},
		{".env", true, true},
		{"api/.env.local", true, true},
		{".ENV. ", true, true},
		{`.ssh\id_rsa`, true, true},
		{".codex/config.toml", true, true},
		{".claude/settings.json", true, true},
		{".git/hooks/pre-commit", true, true},
		{".vscode/tasks.json", false, true},
		{".github/workflows/ci.yml", false, true},
		{".husky/pre-commit", false, true},
		{".devcontainer/devcontainer.json", false, true},
		{".mcp.json", false, true},
		{".githooks/pre-push", false, true},
		{".agents/skills/x/SKILL.md", false, true},
		{"app/.envrc", false, true},
	}
	for _, c := range cases {
		if got := ForbiddenPath(c.path); got != c.forbidden {
			t.Errorf("ForbiddenPath(%q) = %v", c.path, got)
		}
		if got := NeedsReview(c.path); got != c.review {
			t.Errorf("NeedsReview(%q) = %v", c.path, got)
		}
	}
}
