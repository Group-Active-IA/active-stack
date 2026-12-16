package config_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/harness/config"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

// El change active-delivery-opencode entrega la guía por `instructions`, sin
// tocar AGENTS.md: crearlo haría que OpenCode deje de leer ~/.claude/CLAUDE.md.

func installPrimary(t *testing.T, home, settings string) config.Result {
	t.Helper()
	adapter := opencodeAdapter{instr: filepath.Join(filepath.Dir(settings), "AGENTS.md"), settings: settings}
	res, err := config.Install(model.Harness{ID: sddHarnessID, Type: model.HarnessConfig}, []config.AgentAdapter{adapter}, home)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	return res
}

func instructionsOf(t *testing.T, settings string) []string {
	t.Helper()
	var root struct {
		Instructions []string `json:"instructions"`
	}
	if err := json.Unmarshal([]byte(readFile(t, settings)), &root); err != nil {
		t.Fatalf("settings: %v", err)
	}
	return root.Instructions
}

func TestPrimaryAgentGuidance_IsDeliveredThroughInstructions(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".config", "opencode")
	settings := filepath.Join(dir, "opencode.json")
	writeFileForTest(t, settings, `{"instructions":["mine.md","docs/*.md"]}`)

	installPrimary(t, home, settings)

	guidance := filepath.Join(dir, "active-stack", "delivery.md")
	content := readFile(t, guidance)
	for _, want := range []string{"`active-delivery` skill", "Handle routine tasks directly", "usage accounting"} {
		if !strings.Contains(content, want) {
			t.Errorf("guidance missing %q", want)
		}
	}
	want := []string{"mine.md", "docs/*.md", filepath.ToSlash(guidance)}
	if got := instructionsOf(t, settings); !reflect.DeepEqual(got, want) {
		t.Errorf("instructions = %v, want %v", got, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "AGENTS.md")); !os.IsNotExist(err) {
		t.Errorf("AGENTS.md must not be created (stat err = %v)", err)
	}

	before := readFile(t, settings)
	res := installPrimary(t, home, settings)
	if !res.AllAlready {
		t.Error("second install must be AllAlready")
	}
	if readFile(t, settings) != before {
		t.Error("second install changed the settings file")
	}
}

func TestPrimaryAgentGuidance_ProjectEntryIsRelative(t *testing.T) {
	root := t.TempDir()
	settings := filepath.Join(root, ".opencode", "opencode.json")
	installPrimary(t, root, settings)
	want := []string{".opencode/active-stack/delivery.md"}
	if got := instructionsOf(t, settings); !reflect.DeepEqual(got, want) {
		t.Errorf("instructions = %v, want %v", got, want)
	}
}

func TestPrimaryAgentGuidance_SingleBackupBeforeAnyWrite(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".config", "opencode")
	settings := filepath.Join(dir, "opencode.json")
	instr := filepath.Join(dir, "AGENTS.md")
	const originalSettings = `{"theme":"x"}`
	const originalInstr = "mine\n\n<!-- active-stack:sdd-orchestrator -->\nold\n<!-- /active-stack:sdd-orchestrator -->\n"
	writeFileForTest(t, settings, originalSettings)
	writeFileForTest(t, instr, originalInstr)

	orig := config.SnapshotterCreate
	defer func() { config.SnapshotterCreate = orig }()
	var calls [][]string
	config.SnapshotterCreate = func(_ string, paths []string) error {
		calls = append(calls, paths)
		if readFile(t, settings) != originalSettings || readFile(t, instr) != originalInstr {
			t.Error("the backup must run before any file is modified")
		}
		return nil
	}

	installPrimary(t, home, settings)

	want := [][]string{{instr, settings, filepath.Join(dir, "active-stack", "delivery.md")}}
	if !reflect.DeepEqual(calls, want) {
		t.Errorf("backups = %v, want %v", calls, want)
	}
}

func TestPrimaryAgentGuidance_UnexpectedInstructionsAreLeftAlone(t *testing.T) {
	home := t.TempDir()
	settings := filepath.Join(home, ".config", "opencode", "opencode.json")
	writeFileForTest(t, settings, `{"instructions":"mine.md"}`)

	res := installPrimary(t, home, settings)

	if !strings.Contains(readFile(t, settings), `"instructions": "mine.md"`) {
		t.Error("a non-list instructions value must be preserved")
	}
	if len(res.Warnings) == 0 {
		t.Error("expected a warning")
	}
}

func writeFileForTest(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
