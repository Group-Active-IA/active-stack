package assets

import (
	"io/fs"
	"strings"
	"testing"
)

// The design-system skill owns the phone decision and ships the mobile guide
// and base shell next to SKILL.md.
func TestDesignSystemMobileContract(t *testing.T) {
	cases := map[string][]string{
		"skills/design-system/SKILL.md": {
			"`app`", "`responsive`", "`none`", "visual_design.mobile", "Mobile:",
			"only when the product will be used on a phone", "first visual change",
			"references/mobile.md", "references/mobile-shell.html", "bumps `Revision:`",
		},
		"skills/design-system/references/mobile.md": {
			"## Before drawing", "what each role does on entry", "navigation map",
			"## Navigation by platform", "`More`", "## Touch, safe areas and keyboard",
			"## Sheets and gestures", "system back gesture", "## Screen states",
			"offline", "## Type and measures", "(unconfirmed)", "## Self-review before presenting",
			"sidebar", "horizontal scroll", "realistic", "## Presentation", "iOS and Android",
			"design-taste-frontend-v1", "## Desktop",
		},
		"skills/design-system/references/mobile-shell.html": {
			"viewport-fit=cover", "data-platform", "safe-area-inset-bottom",
			`data-pick="ios"`, `data-pick="android"`, "tokens.css",
		},
	}
	for path, wants := range cases {
		data, err := fs.ReadFile(SkillsFS, path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		text := strings.Join(strings.Fields(string(data)), " ")
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s missing %q", path, want)
			}
		}
	}
}
