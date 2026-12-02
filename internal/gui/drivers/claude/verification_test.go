package claude

import (
	"slices"
	"testing"
)

func TestPermissionVerificationIsExplicitAndFiltersAPIEnvironment(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "fixture")
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "fixture")
	t.Setenv("ANTHROPIC_BASE_URL", "fixture")
	t.Setenv("CLAUDE_CONFIG_DIR", "fixture")
	t.Setenv("CLAUDECODE", "fixture")
	t.Setenv("CLAUDE_CODE_CHILD_SESSION", "fixture")
	env := subscriptionEnv()
	for _, secret := range []string{"ANTHROPIC_API_KEY=fixture", "CLAUDE_CODE_OAUTH_TOKEN=fixture", "ANTHROPIC_BASE_URL=fixture", "CLAUDECODE=fixture", "CLAUDE_CODE_CHILD_SESSION=fixture"} {
		if slices.Contains(env, secret) {
			t.Fatalf("unexpected child variable %s", secret)
		}
	}
	if !slices.Contains(env, "CLAUDE_CONFIG_DIR=fixture") {
		t.Fatal("official profile location was dropped")
	}
	if New("claude").Capabilities().Approvals {
		t.Fatal("ordinary chats must remain read-only")
	}
	d := NewPermissionVerification("claude")
	if !d.verifySubscription || !d.Capabilities().Approvals || !d.Capabilities().Diff {
		t.Fatal("verification must require subscription and expose diff and approval")
	}
}
