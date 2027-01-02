package permissions

import (
	"encoding/json"
	"testing"
)

// The user's permission rules survive in every form that the merge accepts.
func TestUnionKeepsRulesOfABaseWithBOMOrComments(t *testing.T) {
	for name, base := range map[string]string{
		"bom":      "\xef\xbb\xbf{\"permissions\":{\"deny\":[\"Read(mine)\"]}}",
		"comments": "{\n// mine\n\"permissions\":{\"deny\":[\"Read(mine)\"]}}",
	} {
		t.Run(name, func(t *testing.T) {
			var got struct {
				Permissions struct{ Deny []string }
			}
			if err := json.Unmarshal(unionClaudeArrays([]byte(base), []byte(`{"permissions":{"deny":["Read(.env)"]}}`)), &got); err != nil {
				t.Fatal(err)
			}
			if len(got.Permissions.Deny) != 2 {
				t.Errorf("deny = %v", got.Permissions.Deny)
			}
		})
	}
}
