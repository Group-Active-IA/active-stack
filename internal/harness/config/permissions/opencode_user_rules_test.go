package permissions_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/filemerge"
	"github.com/Group-Active-IA/active-stack/internal/harness/config/permissions"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

func installOpenCodeOver(t *testing.T, home, content string, tier model.PermissionTier) map[string]json.RawMessage {
	t.Helper()
	path := filepath.Join(home, ".config", "opencode", "opencode.json")
	if content != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := permissions.Install(home, []permissions.PermissionsAdapter{openCodeAdapter()}, tier); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Permission map[string]json.RawMessage `json:"permission"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	return file.Permission
}

func rulesOf(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	members, err := filemerge.JSONMembers(raw)
	if err != nil {
		t.Fatalf("%v: %s", err, raw)
	}
	out := ""
	for _, m := range members {
		out += m.Key + "=" + string(m.Value) + "\n"
	}
	return out
}

func TestOpenCodeKeepsTheRulesOfTheUser(t *testing.T) {
	const user = `{"permission":{
		"bash":{"git push *":"allow","*":"allow","git *":"deny","go test *":"deny","rm -rf *":"allow"},
		"edit":{"*":"allow","*.env":"deny"},
		"webfetch":"deny",
		"skill":{"z-*":"deny","a-*":"allow"}}}`
	home := t.TempDir()
	got := installOpenCodeOver(t, home, user, model.TierBalanceado)

	const mine = "git push *=\"allow\"\ngit *=\"deny\"\n"
	if want := "*=\"ask\"\ngit diff *=\"allow\"\ngit status=\"allow\"\ngo build *=\"allow\"\n" + mine + "go test *=\"deny\"\nrm -rf *=\"deny\"\nrm -rf /*=\"deny\"\n"; rulesOf(t, got["bash"]) != want {
		t.Errorf("bash:\n%s\nwant:\n%s", rulesOf(t, got["bash"]), want)
	}
	if want := "*=\"ask\"\n*.env=\"deny\"\n"; rulesOf(t, got["edit"]) != want {
		t.Errorf("edit:\n%s", rulesOf(t, got["edit"]))
	}
	if string(got["webfetch"]) != `"deny"` || rulesOf(t, got["skill"]) != "z-*=\"deny\"\na-*=\"allow\"\n" {
		t.Errorf("webfetch = %s, skill = %s", got["webfetch"], got["skill"])
	}

	// Changing the tier replaces the rules of the stack, not the user's.
	got = installOpenCodeOver(t, home, "", model.TierBypass)
	if want := "*=\"allow\"\n" + mine + "go test *=\"deny\"\nrm -rf /*=\"deny\"\nrm -rf ~/=\"deny\"\n"; rulesOf(t, got["bash"]) != want {
		t.Errorf("bypass bash:\n%s\nwant:\n%s", rulesOf(t, got["bash"]), want)
	}
	before := rulesOf(t, got["bash"])
	if again := installOpenCodeOver(t, home, "", model.TierBypass); rulesOf(t, again["bash"]) != before {
		t.Errorf("the second install changed the rules:\n%s", rulesOf(t, again["bash"]))
	}
}

func TestOpenCodeDoesNotOpenWhatTheUserClosed(t *testing.T) {
	for name, tt := range map[string]struct{ user, want string }{
		"only some commands":         {`{"permission":{"bash":{"*":"deny","ls *":"allow"}}}`, "*=\"deny\"\nls *=\"allow\"\nrm -rf /*=\"deny\"\nrm -rf ~/=\"deny\"\n"},
		"no commands":                {`{"permission":{"bash":"deny"}}`, "*=\"deny\"\nrm -rf /*=\"deny\"\nrm -rf ~/=\"deny\"\n"},
		"everything":                 {`{"permission":"deny"}`, "*=\"deny\"\nrm -rf /*=\"deny\"\nrm -rf ~/=\"deny\"\n"},
		"a last deny":                {`{"permission":{"bash":{"git push *":"allow","*":"deny","ls *":"allow"}}}`, "*=\"deny\"\nls *=\"allow\"\nrm -rf /*=\"deny\"\nrm -rf ~/=\"deny\"\n"},
		"a last deny for everything": {`{"permission":{"bash":{"git push *":"allow"},"*":"deny"}}`, "*=\"deny\"\nrm -rf /*=\"deny\"\nrm -rf ~/=\"deny\"\n"},
		"everything but one":         {`{"permission":{"*":"deny","bash":{"ls *":"allow"}}}`, "*=\"deny\"\nls *=\"allow\"\nrm -rf /*=\"deny\"\nrm -rf ~/=\"deny\"\n"},
		"everything as an object":    {`{"permission":{"*":{"*":"deny"}}}`, "*=\"deny\"\nrm -rf /*=\"deny\"\nrm -rf ~/=\"deny\"\n"},
	} {
		t.Run(name, func(t *testing.T) {
			got := installOpenCodeOver(t, t.TempDir(), tt.user, model.TierBypass)
			if rulesOf(t, got["bash"]) != tt.want {
				t.Errorf("bash:\n%s\nwant:\n%s", rulesOf(t, got["bash"]), tt.want)
			}
			if name == "everything" && string(got["edit"]) != `"deny"` {
				t.Errorf("edit = %s", got["edit"])
			}
		})
	}
}

// Older versions wrote these rules; they are not the user's.
func TestOpenCodeDropsTheRulesOfEarlierVersions(t *testing.T) {
	got := installOpenCodeOver(t, t.TempDir(), `{"permission":{"bash":{"*":"allow","git commit *":"ask","git push *":"ask","git push":"ask","git push --force *":"ask","git rebase *":"ask","git reset --hard *":"ask"}}}`, model.TierBypass)
	if want := "*=\"allow\"\nrm -rf /*=\"deny\"\nrm -rf ~/=\"deny\"\n"; rulesOf(t, got["bash"]) != want {
		t.Errorf("bash:\n%s", rulesOf(t, got["bash"]))
	}
}

// A rule of the user may be equal to one that a tier writes.
func TestOpenCodeKeepsADenyThatNoTierWrote(t *testing.T) {
	const user = `{"permission":{"external_directory":"deny","bash":{"rm -rf *":"deny"}}}`
	for _, tier := range []model.PermissionTier{model.TierBalanceado, model.TierBypass} {
		got := installOpenCodeOver(t, t.TempDir(), user, tier)
		if string(got["external_directory"]) != `"deny"` || !strings.Contains(rulesOf(t, got["bash"]), "rm -rf *=\"deny\"") {
			t.Errorf("%s: %s, bash:\n%s", tier, got["external_directory"], rulesOf(t, got["bash"]))
		}
	}
}

// An "ask" for everything else also wins over what comes before it.
func TestOpenCodeDoesNotReviveAnOverriddenAllow(t *testing.T) {
	got := installOpenCodeOver(t, t.TempDir(), `{"permission":{"bash":{"git push *":"allow","*":"ask"}}}`, model.TierBalanceado)
	if strings.Contains(rulesOf(t, got["bash"]), "git push") {
		t.Errorf("bash:\n%s", rulesOf(t, got["bash"]))
	}
}

// decide is the last-match-wins rule of OpenCode.
func decide(t *testing.T, permission map[string]json.RawMessage, order []string, tool, input string) string {
	t.Helper()
	match := func(pattern, text string) bool {
		expr := strings.NewReplacer(`\*`, `.*`, `\?`, `.`).Replace(regexp.QuoteMeta(pattern))
		return regexp.MustCompile(`^(?s:` + expr + `)$`).MatchString(text)
	}
	result := "none"
	for _, key := range order {
		if !match(key, tool) {
			continue
		}
		var single string
		if json.Unmarshal(permission[key], &single) == nil {
			result = single
			continue
		}
		rules, err := filemerge.JSONMembers(permission[key])
		if err != nil {
			t.Fatal(err)
		}
		for _, rule := range rules {
			if match(rule.Key, input) {
				result = strings.Trim(string(rule.Value), `"`)
			}
		}
	}
	return result
}

// A tool name can have wildcards, and a later entry wins over an earlier one.
func TestOpenCodeKeepsTheDeniesOfWildcardTools(t *testing.T) {
	for _, tt := range []struct {
		user, tool, input string
		tier              model.PermissionTier
	}{
		{`{"*":{"*.env":"deny"}}`, "read", "a.env", model.TierBalanceado},
		{`{"*":{"*.env":"deny"}}`, "edit", "a.env", model.TierBypass},
		{`{"*":{"*":"ask","*.env":"deny"}}`, "read", "a.env", model.TierBalanceado},
		{`{"web*":"allow","webfetch":"deny"}`, "webfetch", "x", model.TierBalanceado},
		{`{"*":"deny","e*":"allow","edit":{"*":"deny","*.md":"ask"}}`, "edit", "a.env", model.TierEstricto},
		{`{"ba*":"allow"}`, "bash", "rm -rf b", model.TierBalanceado},
		{`{"ba*":"deny"}`, "bash", "ls", model.TierBypass},
		{`{"webfetch":"allow","web*":"deny"}`, "webfetch", "x", model.TierBypass},
		{`{"skill":"allow","*":"deny"}`, "skill", "x", model.TierBypass},
	} {
		home := t.TempDir()
		installOpenCodeOver(t, home, `{"permission":`+tt.user+`}`, tt.tier)
		first := ""
		for i := 0; i < 2; i++ {
			permission := installOpenCodeOver(t, home, "", tt.tier)
			raw, err := os.ReadFile(filepath.Join(home, ".config", "opencode", "opencode.json"))
			if err != nil {
				t.Fatal(err)
			}
			if first == "" {
				first = string(raw)
			} else if first != string(raw) {
				t.Errorf("%s: the file changes on each install", tt.user)
			}
			var file struct {
				Permission json.RawMessage `json:"permission"`
			}
			if err := json.Unmarshal(raw, &file); err != nil {
				t.Fatal(err)
			}
			members, err := filemerge.JSONMembers(file.Permission)
			if err != nil {
				t.Fatal(err)
			}
			var order []string
			for _, m := range members {
				order = append(order, m.Key)
			}
			if got := decide(t, permission, order, tt.tool, tt.input); got != "deny" {
				t.Errorf("%s with %s: %s %q = %s\n%s", tt.user, tt.tier, tt.tool, tt.input, got, file.Permission)
			}
		}
	}
}

// A change in another tool does not turn the deny of a tier into the user's.
func TestOpenCodeTierSwitchAppliesTheTierAfterAUserChange(t *testing.T) {
	for _, edit := range []string{`"deny"`, `{"*":"ask","*.env":"deny"}`} {
		home := t.TempDir()
		installOpenCodeOver(t, home, `{"permission":{"edit":`+edit+`}}`, model.TierEstricto)
		permission := installOpenCodeOver(t, home, "", model.TierBypass)
		if got := string(permission["external_directory"]); got == `"deny"` {
			t.Errorf("edit %s: external_directory is still %s", edit, got)
		}
	}
}

// In a balanced install the same deny can only be the user's.
func TestOpenCodeKeepsADenyAddedAfterTheInstall(t *testing.T) {
	home := t.TempDir()
	installOpenCodeOver(t, home, `{}`, model.TierBalanceado)
	path := filepath.Join(home, ".config", "opencode", "opencode.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	raw, err = filemerge.MergeJSONObjects(raw, []byte(`{"permission":{"external_directory":"deny"}}`))
	if err != nil {
		t.Fatal(err)
	}
	permission := installOpenCodeOver(t, home, string(raw), model.TierBypass)
	if got := string(permission["external_directory"]); got != `"deny"` {
		t.Errorf("external_directory = %s", got)
	}
}
