package providers

import (
	"encoding/json"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

func TestCatalogProjectionPreservesNewHarnessAndJSONContract(t *testing.T) {
	c := &catalog.Catalog{
		Harnesses: []model.Harness{{
			ID: "new-harness", Name: "New Harness", Type: model.HarnessSkill,
			Description:  model.LocalizedText{"es": "Corta", "en": "Short"},
			InstallModes: []model.InstallMode{model.ModeFull},
		}},
		Starters: []model.Starter{{ID: "example", Name: "Example", Harnesses: []string{"new-harness"}}},
	}
	data, err := json.Marshal(ProjectCatalog(c))
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"schemaVersion":1,"harnesses":[{"id":"new-harness","name":"New Harness","description":{"es":"Corta","en":"Short"},"longDescription":{"es":"","en":""},"type":"skill","scope":"global","allAgents":true,"agents":[],"installModes":["full"],"dependsOn":[],"thirdParty":false}],"starters":[{"id":"example","name":"Example","description":{"es":"","en":""},"longDescription":{"es":"","en":""},"harnesses":["new-harness"],"includes":[],"mcpNames":[]}]}`
	if string(data) != want {
		t.Fatalf("JSON = %s, want %s", data, want)
	}
}

func TestEmbeddedCatalogProjectionIsComplete(t *testing.T) {
	c, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	snapshot := ProjectCatalog(c)
	if len(snapshot.Harnesses) != len(c.Harnesses) || len(snapshot.Starters) != len(c.Starters) {
		t.Fatalf("projection omitted catalog entries")
	}
	for i, h := range c.Harnesses {
		if snapshot.Harnesses[i].ID != h.ID {
			t.Fatalf("harness %d = %q, want %q", i, snapshot.Harnesses[i].ID, h.ID)
		}
	}
}
