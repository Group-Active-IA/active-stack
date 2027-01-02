package filemerge

import (
	"strings"
	"testing"
)

const tomlWithComments = `model = "x"

[mcp_servers.engram] # memory
command = "engram"

[mcp_servers.engram.env] # its variables
TOKEN = "t"

[mcp_servers.mine] # my server
command = "mine"
rows = [
  ["mcp_servers.engram"]
]

[[profiles]] # a list
name = "a"

[projects."C:\\work"] # trusted
trust_level = "trusted"
`

const tomlAfterEngram = `[mcp_servers.mine] # my server
command = "mine"
rows = [
  ["mcp_servers.engram"]
]

[[profiles]] # a list
name = "a"

[projects."C:\\work"] # trusted
trust_level = "trusted"
`

func TestRemoveTOMLSectionUnderstandsHeadersWithComments(t *testing.T) {
	got, err := RemoveTOMLSection(tomlWithComments, "mcp_servers.engram")
	if err != nil {
		t.Fatal(err)
	}
	if want := "model = \"x\"\n\n\n" + tomlAfterEngram; got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestUpsertTOMLSectionReplacesATableWithACommentedHeader(t *testing.T) {
	got, err := UpsertTOMLSection(tomlWithComments, "mcp_servers.engram", `command = "new"`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "model = \"x\"\n\n\n" + tomlAfterEngram + "\n[mcp_servers.engram]\ncommand = \"new\"\n"; got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestUpsertTOMLTableValuesStaysInsideItsTable(t *testing.T) {
	in := "[sandbox] # limits\nnetwork = true\nkeep = 1\n\n[other] # mine\nnetwork = true\n"
	got, err := UpsertTOMLTableValues(in, "sandbox", map[string]string{"network": "false"})
	if err != nil {
		t.Fatal(err)
	}
	if want := "[sandbox] # limits\nkeep = 1\n\nnetwork = false\n[other] # mine\nnetwork = true\n"; got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestUpsertTOMLTopLevelIgnoresBracketsInsideAnArray(t *testing.T) {
	got, err := UpsertTOMLTopLevel("rows = [\n  [\"a\"]\n]\n\n[t]\nx = 1\n", map[string]string{"mode": `"m"`})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "]\n\nmode = \"m\"\n[t]") {
		t.Errorf("got:\n%s", got)
	}
}

func TestUpsertTOMLKeepsTheCommentsAboveTheNextTableWithIt(t *testing.T) {
	top, err := UpsertTOMLTopLevel("model = \"m\"\n\n# about t\n[t]\nx = 1\n", map[string]string{"mode": `"a"`})
	if want := "model = \"m\"\n\nmode = \"a\"\n# about t\n[t]\nx = 1\n"; err != nil || top != want {
		t.Errorf("top level: %v\n%s", err, top)
	}
	table, err := UpsertTOMLTableValues("[t]\nx = 1\n# about u\n[u]\ny = 2\n", "t", map[string]string{"z": "3"})
	if want := "[t]\nx = 1\nz = 3\n# about u\n[u]\ny = 2\n"; err != nil || table != want {
		t.Errorf("table: %v\n%s", err, table)
	}
}

func TestUpsertTOMLAgainDoesNotAddBlankLines(t *testing.T) {
	for name, upsert := range map[string]func(string) (string, error){
		"top level": func(c string) (string, error) { return UpsertTOMLTopLevel(c, map[string]string{"mode": `"a"`}) },
		"table":     func(c string) (string, error) { return UpsertTOMLTableValues(c, "t", map[string]string{"z": "3"}) },
	} {
		first, err := upsert("model = \"m\"\n")
		if err != nil {
			t.Fatal(err)
		}
		if second, err := upsert(first); err != nil || second != first {
			t.Errorf("%s: %v\n%q\nwas:\n%q", name, err, second, first)
		}
	}
}
