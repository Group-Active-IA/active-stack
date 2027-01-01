package catalog

import (
	"regexp"
	"testing"
)

// [EQ] Fase 7 (R-20) T-F7-3: los `ref` de los tres repos externos propios son
// SHA completos de 40 caracteres y coinciden con el merge aprobado de cada uno.
var fullSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)

func refOf(t *testing.T, id string) (repo, ref string) {
	t.Helper()
	c, err := Load()
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}
	h, ok := c.ByID(id)
	if !ok {
		t.Fatalf("harness %q missing", id)
	}
	if h.Source == nil {
		t.Fatalf("harness %q has no source", id)
	}
	return h.Source.Repo, h.Source.Ref
}

func TestExternalRefsAreFullSHAs(t *testing.T) {
	for _, id := range []string{"active-orchestrator", "roadmap-generator", "agent-instruction"} {
		t.Run(id, func(t *testing.T) {
			_, ref := refOf(t, id)
			if !fullSHA.MatchString(ref) {
				t.Fatalf("ref %q is not a full 40-char lowercase SHA", ref)
			}
		})
	}
}

func TestActiveOrchestratorRefIsChecklistBenefitsMerge(t *testing.T) {
	repo, ref := refOf(t, "active-orchestrator")
	if repo != "Group-Active-IA/active-orchestrator" || ref != "af4a0e645293eed000ddbaef7e1bfbdd3d3bbe13" {
		t.Fatalf("got %s@%s", repo, ref)
	}
}

func TestRoadmapGeneratorRefIsSequentialReviewMerge(t *testing.T) {
	repo, ref := refOf(t, "roadmap-generator")
	if repo != "Group-Active-IA/roadmap-generator" || ref != "0c0ce1f42610720a87b0bc4ef6ebcb6264e6436f" {
		t.Fatalf("got %s@%s", repo, ref)
	}
}

func TestAgentInstructionRefIsNoDuplicateMerge(t *testing.T) {
	repo, ref := refOf(t, "agent-instruction")
	if repo != "JuanCruzRobledo/agent-instruction" || ref != "f03b4077f8b1a01013456a1addaf9094df9a75c4" {
		t.Fatalf("got %s@%s", repo, ref)
	}
}

// Estas skills de terceros cambiaron de carpeta y dejaron de instalarse porque
// seguían la última versión. Quedan fijas a un commit revisado.
func TestMovedThirdPartySkillsArePinned(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}
	for id, want := range map[string]string{
		"code-review-excellence":      "wshobson/agents plugins/developer-essentials/skills/code-review-excellence",
		"fastapi-templates":           "wshobson/agents plugins/api-scaffolding/skills/fastapi-templates",
		"python-testing-patterns":     "wshobson/agents plugins/python-development/skills/python-testing-patterns",
		"agile-product-owner":         "alirezarezvani/claude-skills product-team/agile-product-owner/skills/agile-product-owner",
		"websocket-engineer":          "Jeffallan/claude-skills plugin/skills/websocket-engineer",
		"vercel-react-best-practices": "vercel-labs/agent-skills skills/react-best-practices",
		"playwright-best-practices":   "currents-dev/playwright-best-practices-skill playwright-best-practices",
	} {
		t.Run(id, func(t *testing.T) {
			h, ok := c.ByID(id)
			if !ok || h.Source == nil {
				t.Fatalf("harness %q missing or without source", id)
			}
			if got := h.Source.Repo + " " + h.Source.Path; got != want {
				t.Errorf("source = %q, want %q", got, want)
			}
			if !fullSHA.MatchString(h.Source.Ref) {
				t.Errorf("ref %q is not a full 40-char lowercase SHA", h.Source.Ref)
			}
		})
	}
}
