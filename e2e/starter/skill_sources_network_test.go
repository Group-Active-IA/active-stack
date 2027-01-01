//go:build e2e_network

package starter

import (
	"net/http"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/catalog"
)

// TestNetwork_EverySkillSourceExists asks GitHub for the SKILL.md of every
// remote skill in the catalog, without cloning. Best-effort skills count too:
// the installer tolerates a missing one, so nobody notices when it moves.
func TestNetwork_EverySkillSourceExists(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatalf("catalog.Load() error = %v", err)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	checked := 0
	for _, h := range cat.Harnesses {
		if h.Source == nil || h.Source.Repo == "" {
			continue
		}
		checked++
		t.Run(h.ID, func(t *testing.T) {
			t.Parallel()
			ref := h.Source.Ref
			if ref == "" || ref == "latest" {
				ref = "HEAD"
			}
			// Same lookup as the installer: the explicit path, or the root and
			// then a folder named after the skill.
			candidates := []string{"SKILL.md", h.ID + "/SKILL.md"}
			if h.Source.Path != "" {
				candidates = []string{h.Source.Path + "/SKILL.md"}
			}
			for _, file := range candidates {
				url := "https://raw.githubusercontent.com/" + h.Source.Repo + "/" + ref + "/" + file
				resp, err := client.Head(url)
				if err != nil {
					t.Fatalf("could not reach GitHub: %v", err)
				}
				resp.Body.Close()
				switch resp.StatusCode {
				case http.StatusOK:
					return
				case http.StatusNotFound:
				default:
					t.Fatalf("%s: unexpected status %s", url, resp.Status)
				}
			}
			t.Errorf("SKILL.md not found in %s@%s (tried %v)", h.Source.Repo, h.Source.Ref, candidates)
		})
	}
	if checked == 0 {
		t.Fatal("the catalog has no remote skills to check")
	}
}
