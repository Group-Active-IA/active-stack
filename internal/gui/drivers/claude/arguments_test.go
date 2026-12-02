package claude

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func flagValue(t *testing.T, args []string, flag string) string {
	t.Helper()
	i := slices.Index(args, flag)
	if i < 0 || i+1 >= len(args) {
		t.Fatalf("%s missing from %v", flag, args)
	}
	return args[i+1]
}

func TestEditProfileOffersReadWithSecretDenyRules(t *testing.T) {
	args := arguments(true, "")
	if got := flagValue(t, args, "--tools"); got != "Edit,Write,Read" {
		t.Fatalf("tools = %q", got)
	}
	if got := flagValue(t, args, "--permission-mode"); got != "default" {
		t.Fatalf("permission mode = %q", got)
	}
	var settings struct {
		DisableAllHooks bool `json:"disableAllHooks"`
		Permissions     struct {
			Ask  []string `json:"ask"`
			Deny []string `json:"deny"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal([]byte(flagValue(t, args, "--settings")), &settings); err != nil {
		t.Fatal(err)
	}
	if !settings.DisableAllHooks || !slices.Equal(settings.Permissions.Ask, []string{"Edit", "Write"}) {
		t.Fatalf("settings = %+v", settings)
	}
	for _, rule := range []string{"Read(**/.env)", "Read(**/.env.*)", "Read(**/*.pem)", "Read(**/*.key)", "Read(**/id_rsa)"} {
		if !slices.Contains(settings.Permissions.Deny, rule) {
			t.Errorf("deny rules lack %s", rule)
		}
	}
	if slices.Contains(settings.Permissions.Ask, "Read") {
		t.Fatal("Read must not raise panel approvals")
	}
}

func TestReadOnlyProfileKeepsNoTools(t *testing.T) {
	args := arguments(false, "model-x")
	if got := flagValue(t, args, "--tools"); got != "" {
		t.Fatalf("tools = %q", got)
	}
	if got := flagValue(t, args, "--permission-mode"); got != "plan" {
		t.Fatalf("permission mode = %q", got)
	}
	if got := flagValue(t, args, "--model"); got != "model-x" {
		t.Fatalf("model = %q", got)
	}
}

// A Read that Claude Code still escalates (for instance outside the project)
// is never shown as a review: it is denied and the session continues.
func TestReadPermissionRequestIsDeniedWithoutApproval(t *testing.T) {
	s, p, file := fixture(t)
	var event wireEvent
	event.Type, event.RequestID = "control_request", "read-one"
	event.Request.Subtype, event.Request.Tool = "can_use_tool", "Read"
	event.Request.Input, _ = json.Marshal(map[string]string{"file_path": file})
	if !p.decode(s, event) {
		t.Fatal("deny should preserve the session")
	}
	expectDecision(t, s, drivers.Deny)
	if len(s.events) != 0 {
		t.Fatal("a Read request raised an approval")
	}
}
