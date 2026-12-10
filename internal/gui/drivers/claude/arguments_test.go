package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// The machine's own managed policy must not change these tests.
func init() { managedSettingsFunc = func() []string { return nil } }

func flagValue(t *testing.T, args []string, flag string) string {
	t.Helper()
	i := slices.Index(args, flag)
	if i < 0 || i+1 >= len(args) {
		t.Fatalf("%s missing from %v", flag, args)
	}
	return args[i+1]
}

type inlineSettings struct {
	DisableAllHooks bool `json:"disableAllHooks"`
	Permissions     struct {
		Ask  []string `json:"ask"`
		Deny []string `json:"deny"`
	} `json:"permissions"`
}

func parseSettings(t *testing.T, args []string) inlineSettings {
	t.Helper()
	var settings inlineSettings
	if err := json.Unmarshal([]byte(flagValue(t, args, "--settings")), &settings); err != nil {
		t.Fatal(err)
	}
	return settings
}

func TestEditProfileOffersReadWithSecretDenyRules(t *testing.T) {
	args := arguments(true, "", nil, true)
	if got := flagValue(t, args, "--tools"); got != "Edit,Write,Read,Glob,Grep,AskUserQuestion,TaskCreate,TaskUpdate,TaskList,TaskGet,TodoWrite,Bash,Task,Monitor,TaskStop,ToolSearch,WebSearch,WebFetch,Skill,NotebookEdit,EnterPlanMode,ExitPlanMode" {
		t.Fatalf("tools = %q", got)
	}
	if got := flagValue(t, args, "--permission-mode"); got != "default" {
		t.Fatalf("permission mode = %q", got)
	}
	// Decision of Juan Cruz (2026-12-07): the chat loads the person's and the project's
	// skills and context. Local-only settings stay out unless the project's hooks switch is
	// on (see resume_hooks_test.go). The inline settings below keep
	// Edit and Write on "ask" and hooks off by default, so a loaded "allow" rule cannot skip the approval.
	if got := flagValue(t, args, "--setting-sources"); got != "user,project" {
		t.Fatalf("setting sources = %q", got)
	}
	settings := parseSettings(t, args)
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

func TestPersonalReadDenialsJoinTheFixedList(t *testing.T) {
	args := arguments(true, "", []string{"Read(datos/**)", "Read(**/.env)"}, true)
	deny := parseSettings(t, args).Permissions.Deny
	if !slices.Contains(deny, "Read(datos/**)") || !slices.Contains(deny, "Read(**/.env)") {
		t.Fatalf("deny = %v", deny)
	}
	if n := strings.Count(strings.Join(deny, "\n"), "Read(**/.env)\n"); n > 1 {
		t.Fatalf("duplicate rule in %v", deny)
	}
}

func TestReadIsNotOfferedWhenPersonalDenialsCannotBeLoaded(t *testing.T) {
	args := arguments(true, "", nil, false)
	if got := flagValue(t, args, "--tools"); got != "Edit,Write,AskUserQuestion,TaskCreate,TaskUpdate,TaskList,TaskGet,TodoWrite,Bash,Task,Monitor,TaskStop,ToolSearch,WebSearch,WebFetch,Skill,NotebookEdit,EnterPlanMode,ExitPlanMode" {
		t.Fatalf("tools = %q", got)
	}
}

func TestReadOnlyProfileKeepsNoTools(t *testing.T) {
	args := arguments(false, "model-x", []string{"Read(x)"}, true)
	if got := flagValue(t, args, "--tools"); got != "" {
		t.Fatalf("tools = %q", got)
	}
	if got := flagValue(t, args, "--permission-mode"); got != "plan" {
		t.Fatalf("permission mode = %q", got)
	}
	if got := flagValue(t, args, "--model"); got != "model-x" {
		t.Fatalf("model = %q", got)
	}
	if strings.Contains(flagValue(t, args, "--settings"), "Read") {
		t.Fatal("the read-only profile carries Read rules")
	}
}

func writeSettings(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ".claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".claude", name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// A file with a common name is blocked only by the person's own rule. The
// panel keeps --setting-sources empty, so the rule has to be copied inline.
func TestCustomRuleForCommonFileNameIsPreserved(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	writeSettings(t, dir, "settings.json", `{"permissions":{"deny":["Read(notas.txt)","Bash(rm *)"],"allow":["Read(**)"]},"hooks":{"x":1}}`)
	rules, ok := readDenyRules(home, dir)
	if !ok || !slices.Equal(rules, []string{"Read(notas.txt)"}) {
		t.Fatalf("rules = %v, ok = %v", rules, ok)
	}
	deny := parseSettings(t, arguments(true, "", rules, ok)).Permissions.Deny
	if !slices.Contains(deny, "Read(notas.txt)") {
		t.Fatalf("deny = %v", deny)
	}
}

// A negation pattern is meant to carve an exception out of rules from its own
// source. Once every source's Read deny rules are copied into one inline
// list, a negation from the project settings would reach across sources and
// could cancel a user denial or even a fixed rule of the panel. The panel
// must drop imported negations rather than let them escape their source.
func TestProjectNegationCannotLiftAUserDenialOrAFixedRule(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	writeSettings(t, home, "settings.json", `{"permissions":{"deny":["Read(fixture.txt)"]}}`)
	writeSettings(t, dir, "settings.json", `{"permissions":{"deny":["Read(!fixture.txt)"]}}`)
	rules, ok := readDenyRules(home, dir)
	if !ok {
		t.Fatalf("ok = %v", ok)
	}
	if slices.ContainsFunc(rules, func(r string) bool { return strings.Contains(r, "!") }) {
		t.Fatalf("a negation pattern reached the inline list: %v", rules)
	}
	if !slices.Contains(rules, "Read(fixture.txt)") {
		t.Fatalf("the user's own denial was dropped: %v", rules)
	}

	deny := parseSettings(t, arguments(true, "", rules, ok)).Permissions.Deny
	if !slices.Contains(deny, "Read(fixture.txt)") {
		t.Fatalf("user denial missing from --settings: %v", deny)
	}
	for _, fixed := range baseReadDeny {
		if !slices.Contains(deny, fixed) {
			t.Fatalf("fixed rule %s missing from --settings: %v", fixed, deny)
		}
	}
	if slices.ContainsFunc(deny, func(r string) bool { return strings.Contains(r, "!") }) {
		t.Fatalf("a negation pattern reached the final --settings deny list: %v", deny)
	}
}

func TestOrdinaryPersonalDenialStillJoinsTheInlineList(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	writeSettings(t, dir, "settings.json", `{"permissions":{"deny":["Read(secretos/**)"]}}`)
	rules, ok := readDenyRules(home, dir)
	if !ok || !slices.Contains(rules, "Read(secretos/**)") {
		t.Fatalf("rules = %v, ok = %v", rules, ok)
	}
}

func TestOnlyReadDenyRulesAreCopiedFromEverySource(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	writeSettings(t, home, "settings.json", `{"permissions":{"deny":["Read(/privado/**)","Read(~/otro/**)"],"allow":["Edit"]},"hooks":{}}`)
	writeSettings(t, dir, "settings.local.json", `{"permissions":{"deny":["Read","Edit(x)"]}}`)
	rules, ok := readDenyRules(home, dir)
	want := []string{"Read(~/.claude/privado/**)", "Read(~/otro/**)", "Read"}
	if !ok || !slices.Equal(rules, want) {
		t.Fatalf("rules = %v, ok = %v", rules, ok)
	}
}

func TestProjectRootRelativeRuleBecomesAbsolute(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	writeSettings(t, dir, "settings.json", `{"permissions":{"deny":["Read(/datos/**)","Read(//abs/x)","Read(./y)"]}}`)
	rules, ok := readDenyRules(home, dir)
	anchored := "Read(//" + posixAbsolute(dir) + "/datos/**)"
	want := []string{anchored, "Read(//abs/x)", "Read(./y)"}
	if !ok || !slices.Equal(rules, want) {
		t.Fatalf("rules = %v, ok = %v", rules, ok)
	}
	if strings.HasPrefix(posixAbsolute(dir), "/") || strings.Contains(posixAbsolute(dir), `\`) || strings.Contains(posixAbsolute(dir), ":") {
		t.Fatalf("absolute spelling = %q", posixAbsolute(dir))
	}
}

func TestUnreadableSettingsFailClosed(t *testing.T) {
	for name, body := range map[string]string{
		"json":     `{"permissions":`,
		"rule":     `{"permissions":{"deny":["Read(broken"]}}`,
		"not text": `{"permissions":{"deny":[3]}}`,
		"empty":    `{"permissions":{"deny":["Read()"]}}`,
	} {
		t.Run(name, func(t *testing.T) {
			home, dir := t.TempDir(), t.TempDir()
			writeSettings(t, dir, "settings.json", body)
			if rules, ok := readDenyRules(home, dir); ok || rules != nil {
				t.Fatalf("rules = %v, ok = %v", rules, ok)
			}
		})
	}
}

func TestMissingSettingsAreNotAnError(t *testing.T) {
	rules, ok := readDenyRules(t.TempDir(), t.TempDir())
	if !ok || len(rules) != 0 {
		t.Fatalf("rules = %v, ok = %v", rules, ok)
	}
}

func TestLinkedWorktreeAlsoReadsLocalSettingsOfItsCheckout(t *testing.T) {
	home, main, linked := t.TempDir(), t.TempDir(), t.TempDir()
	gitdir := filepath.Join(main, ".git", "worktrees", "w")
	if err := os.MkdirAll(gitdir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitdir, "commondir"), []byte("../.."), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(linked, ".git"), []byte("gitdir: "+gitdir+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	writeSettings(t, main, "settings.local.json", `{"permissions":{"deny":["Read(secretos.txt)"]}}`)
	rules, ok := readDenyRules(home, linked)
	if !ok || !slices.Equal(rules, []string{"Read(secretos.txt)"}) {
		t.Fatalf("rules = %v, ok = %v", rules, ok)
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
	// The refusal is shown as a failed tool result, never as an approval.
	if got := <-s.events; got.Approval != nil || got.Type != "tool.result" || !got.Failed {
		t.Fatalf("a Read request raised %+v", got)
	}
}

func TestRulesFileIsAppendedOnlyThroughTheDedicatedFlag(t *testing.T) {
	args := arguments(true, "", nil, true)
	for _, arg := range args {
		if arg == "--append-system-prompt-file" {
			t.Fatal("rules flag must be added by Start, only when a file exists")
		}
	}
	for _, flag := range []string{"--setting-sources"} {
		if !slices.Contains(args, flag) {
			t.Fatalf("isolation flag %s must stay", flag)
		}
	}
	if slices.Contains(args, "--disable-slash-commands") {
		t.Fatal("slash commands and skills are part of the chat now")
	}
}

func TestSlashMessagesOnlyPassForCommandsTheSessionReported(t *testing.T) {
	s := &conversation{}
	if !s.allowedSlash("hola") || s.allowedSlash("/compact") || s.allowedSlash("/") {
		t.Fatal("before the init message no slash command may pass")
	}
	catalog := s.learnCatalog(wireEvent{SlashCommands: []string{"compact", "opsx:apply", "bad name", "../x"}, Skills: []string{"sdd-orchestrator"}})
	if len(catalog.Commands) != 2 || len(catalog.Skills) != 1 {
		t.Fatalf("catalog = %+v", catalog)
	}
	for text, want := range map[string]bool{"/compact": true, "/opsx:apply cambio": true, "/sdd-orchestrator": true, "/borrar-todo": false, "/ ../x": false, "/../x": false} {
		if got := s.allowedSlash(text); got != want {
			t.Errorf("%q = %v, want %v", text, got, want)
		}
	}
}
