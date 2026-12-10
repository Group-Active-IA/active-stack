package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestWebSkillAndNotebookToolsAreShownForApproval(t *testing.T) {
	s, p, _ := fixture(t)
	if err := os.WriteFile(filepath.Join(s.directory, "n.ipynb"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ tool, input string }{
		{"WebSearch", `{"query":"precio del dólar"}`},
		{"WebFetch", `{"url":"https://example.com/a?b=1","prompt":"resumí"}`},
		{"Skill", `{"skill":"emil-design-eng","args":"x"}`},
		{"NotebookEdit", `{"notebook_path":"n.ipynb","new_source":"print(1)","cell_type":"code","edit_mode":"insert"}`},
	}
	for i, c := range cases {
		id := "w" + string(rune('a'+i))
		p.decode(s, request(t, id, c.tool, c.input))
		got := (<-s.events).Approval
		if got == nil || got.Kind != drivers.KindTool || got.Tool != c.tool || got.Input != c.input {
			t.Fatalf("%s: approval = %+v", c.tool, got)
		}
		if err := p.handle(s, action{requestID: id, decision: drivers.Allow}); err != nil {
			t.Fatal(err)
		}
		expectDecision(t, s, drivers.Allow)
		<-s.events
	}
}

func TestExtraToolsWithUnknownOrUnsafeInputAreDenied(t *testing.T) {
	s, p, _ := fixture(t)
	if err := os.WriteFile(filepath.Join(s.directory, "n.ipynb"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	bad := []struct{ tool, input string }{
		{"WebSearch", `{"query":"x","extra":1}`},
		{"WebSearch", `{"query":""}`},
		{"WebFetch", `{"url":"file:///etc/passwd","prompt":"x"}`},
		{"WebFetch", `{"url":"https://user:pw@example.com","prompt":"x"}`},
		{"Skill", `{"skill":"","args":""}`},
		{"NotebookEdit", `{"notebook_path":"../n.ipynb","new_source":"x"}`},
		{"NotebookEdit", `{"notebook_path":"README.md","new_source":"x"}`},
		{"NotebookEdit", `{"notebook_path":"n.ipynb","new_source":"x","edit_mode":"wipe"}`},
		{"NotebookEdit", `{"notebook_path":"n.ipynb","new_source":"x","surprise":true}`},
		{"Grep", `{"pattern":"x"}`},
		{"ToolSearch", `{"query":"select:x"}`},
	}
	for i, c := range bad {
		p.decode(s, request(t, "d"+string(rune('a'+i)), c.tool, c.input))
		expectDecision(t, s, drivers.Deny)
	}
}

func TestWriteOverwriteShowsTheDiskContentAsBefore(t *testing.T) {
	s, p, file := fixture(t)
	var e = request(t, "o1", "Write", `{"file_path":"README.md","content":"nuevo"}`)
	p.decode(s, e)
	got := (<-s.events).Approval
	if got == nil || got.Operation != drivers.EditFile || got.Before != "original" || got.After != "nuevo" || got.Path != "README.md" {
		t.Fatalf("approval = %+v", got)
	}
	// Same content, binary content and large files are refused.
	p.decode(s, request(t, "o2", "Write", `{"file_path":"README.md","content":"original"}`))
	expectDecision(t, s, drivers.Deny)
	if err := os.WriteFile(file, []byte("a\x00b"), 0o600); err != nil {
		t.Fatal(err)
	}
	p.decode(s, request(t, "o3", "Write", `{"file_path":"README.md","content":"x"}`))
	expectDecision(t, s, drivers.Deny)
	if err := os.WriteFile(file, []byte(strings.Repeat("a", maxOverwrite+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	p.decode(s, request(t, "o4", "Write", `{"file_path":"README.md","content":"x"}`))
	expectDecision(t, s, drivers.Deny)
}

func TestEditReplaceAllIsReviewedAsReplaceAll(t *testing.T) {
	s, p, _ := fixture(t)
	p.decode(s, request(t, "r1", "Edit", `{"file_path":"README.md","old_string":"original","new_string":"x","replace_all":true}`))
	got := (<-s.events).Approval
	if got == nil || !got.ReplaceAll || got.Operation != drivers.EditFile {
		t.Fatalf("approval = %+v", got)
	}
}

func TestRememberedRulesForNewTools(t *testing.T) {
	rule := func(tool, input string) []any {
		return rememberedRule(&approval{tool: tool, kind: drivers.KindTool, input: []byte(input)}, drivers.AllowSession)
	}
	if rule("NotebookEdit", `{"notebook_path":"n.ipynb"}`) != nil {
		t.Fatal("NotebookEdit must never be remembered")
	}
	if rule("WebFetch", `{"url":"nope"}`) != nil {
		t.Fatal("a URL without host must not be remembered")
	}
	for tool, input := range map[string]string{"WebFetch": `{"url":"https://example.com/x"}`, "Skill": `{"skill":"s"}`, "WebSearch": `{"query":"q"}`} {
		if rule(tool, input) == nil {
			t.Fatalf("%s should be rememberable", tool)
		}
	}
}
