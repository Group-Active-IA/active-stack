package catalog

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/assets"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

func TestGUIEntrypointsAreScopedAndEmbedded(t *testing.T) {
	catalog, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id     string
		kind   model.HarnessType
		agents []model.Agent
	}{
		{"active-ui", model.HarnessSkill, []model.Agent{model.AgentClaude, model.AgentCodex}},
		{"ui-command", model.HarnessCommand, []model.Agent{model.AgentClaude, model.AgentOpenCode}},
	} {
		harness, ok := catalog.ByID(tc.id)
		if !ok || harness.Type != tc.kind || !harness.InMode(model.ModeLite) || !harness.InMode(model.ModeFull) {
			t.Errorf("missing Lite/Full %s harness %s", tc.kind, tc.id)
			continue
		}
		if len(harness.Agents) != len(tc.agents) {
			t.Errorf("%s agents = %v, want %v", tc.id, harness.Agents, tc.agents)
		}
		for _, agent := range tc.agents {
			if !harness.SupportsAgent(agent) {
				t.Errorf("%s missing agent %s", tc.id, agent)
			}
		}
	}
	for _, tc := range []struct {
		files fs.FS
		path  string
		want  []string
	}{
		{assets.SkillsFS, "skills/active-ui/SKILL.md", []string{"active-stack gui --detach --json", "active-stack gui --status --json", "active-stack gui --stop --json", "levantá la UI", "open the UI"}},
		{assets.CommandsFS, "commands/claude/active/ui.md", []string{"active-stack gui --detach --json"}},
		{assets.CommandsFS, "commands/opencode/active-ui.md", []string{"active-stack gui --detach --json"}},
	} {
		body, err := fs.ReadFile(tc.files, tc.path)
		if err != nil {
			t.Error(err)
			continue
		}
		for _, want := range tc.want {
			if !strings.Contains(string(body), want) {
				t.Errorf("%s lacks %q", tc.path, want)
			}
		}
		if strings.Contains(string(body), "$ARGUMENTS") || strings.Contains(string(body), "#code=") {
			t.Errorf("%s forwards arbitrary arguments or handles an access URL", tc.path)
		}
	}
}
