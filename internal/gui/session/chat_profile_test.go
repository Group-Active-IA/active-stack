package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/update"
)

func TestCodexChatReadsSavedTierAtStart(t *testing.T) {
	home := t.TempDir()
	path := update.StatePath(home)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, state string
		want        model.PermissionTier
		fallback    bool
	}{
		{"missing", "", model.TierEstricto, true},
		{"balanced", `{"version":1,"agents":{"codex":{"tier":"balanceado"}}}`, model.TierBalanceado, false},
		{"bypass", `{"version":1,"agents":{"codex":{"tier":"bypass"}}}`, model.TierBypass, false},
		{"strict", `{"version":1,"agents":{"codex":{"tier":"estricto"}}}`, model.TierEstricto, false},
		{"invalid", `{"version":1,"agents":{"codex":{"tier":"other"}}}`, model.TierEstricto, true},
		{"unreadable", `{`, model.TierEstricto, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.state != "" {
				if err := os.WriteFile(path, []byte(test.state), 0600); err != nil {
					t.Fatal(err)
				}
			}
			tier, fallback := codexChatTier(home)
			if tier != test.want || fallback != test.fallback {
				t.Fatalf("got %q, fallback=%v", tier, fallback)
			}
		})
	}
}
