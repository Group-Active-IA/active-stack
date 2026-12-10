package session

import (
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestBuildCommandsSeparatesStackFromTheRestAndAddsNothing(t *testing.T) {
	got := buildCommands(&drivers.Catalog{
		Commands: []string{"compact", "opsx:apply", "clear", "mi-comando"},
		Skills:   []string{"sdd-orchestrator", "code-review", "kb-creator", "propia", "compact"},
	}, map[string]bool{"propia": true})
	names := map[string]ChatCommand{}
	for _, c := range got {
		names[c.Name] = c
	}
	if len(got) != 8 {
		t.Fatalf("duplicates or additions: %+v", got)
	}
	for _, name := range []string{"sdd-orchestrator", "opsx:apply", "kb-creator", "propia"} {
		if !names[name].Stack {
			t.Errorf("%s must be Active Stack", name)
		}
	}
	for _, name := range []string{"compact", "clear", "code-review", "mi-comando"} {
		if names[name].Stack {
			t.Errorf("%s must not be Active Stack", name)
		}
	}
	if names["compact"].Kind != "skill" || names["clear"].Kind != "command" {
		t.Fatalf("kinds = %+v %+v", names["compact"], names["clear"])
	}
	for i, c := range got {
		if !c.Stack {
			for _, rest := range got[i:] {
				if rest.Stack {
					t.Fatal("stack entries must come first")
				}
			}
			break
		}
	}
}

func TestBuildCommandsCarriesDescriptions(t *testing.T) {
	got := buildCommands(&drivers.Catalog{Commands: []string{"compact"}, Descriptions: map[string]string{"compact": "Resume la conversación"}, Hints: map[string]string{"compact": "[foco]"}}, nil)
	if len(got) != 1 || got[0].Description != "Resume la conversación" || got[0].Hint != "[foco]" {
		t.Fatalf("got %+v", got)
	}
}

func TestBuildCommandsWithoutACatalogIsEmpty(t *testing.T) {
	if got := buildCommands(nil, nil); got != nil {
		t.Fatalf("got %+v", got)
	}
}
