package filemerge

import "testing"

func TestMergeKeepsTheOrderOfTheKeys(t *testing.T) {
	base := "\xef\xbb\xbf" + `{"z":1, // mine
	"agent":{"rules":{"git push *":"allow","*":"ask","git *":"deny"}},"list":[{"b":1,"a":2}],"old":{"y":1,"x":2},}`
	overlay := `{"new":{"d":1,"c":2},"agent":{"rules":{"first":"x"}},"old":{"__replace__":{"x":1,"w":2,"y":3}}}`
	want := `{
  "z": 1,
  "agent": {
    "rules": {
      "git push *": "allow",
      "*": "ask",
      "git *": "deny",
      "first": "x"
    }
  },
  "list": [
    {
      "b": 1,
      "a": 2
    }
  ],
  "old": {
    "x": 1,
    "w": 2,
    "y": 3
  },
  "new": {
    "c": 2,
    "d": 1
  }
}
`
	got, err := MergeJSONObjects([]byte(base), []byte(overlay))
	if err != nil || string(got) != want {
		t.Fatalf("%v\n%s", err, got)
	}
	again, err := MergeJSONObjects(got, []byte(overlay))
	if err != nil || string(again) != want {
		t.Errorf("second merge changed the file: %v\n%s", err, again)
	}
}
