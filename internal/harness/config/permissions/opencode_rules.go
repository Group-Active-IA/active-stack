package permissions

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/filemerge"
)

// matchesTool matches a tool name as OpenCode does: "*" is any text and "?" any
// character.
func matchesTool(pattern, tool string) bool {
	expr := strings.NewReplacer(`\*`, `.*`, `\?`, `.`).Replace(regexp.QuoteMeta(pattern))
	matched, err := regexp.MatchString(`^(?s:`+expr+`)$`, tool)
	return err == nil && matched
}

// rules is a permission value in order. A single value applies to everything.
type rules struct{ members []filemerge.JSONMember }

func newRules(raw json.RawMessage) rules {
	if raw == nil {
		return rules{}
	}
	var single string
	if json.Unmarshal(raw, &single) == nil {
		return rules{[]filemerge.JSONMember{{Key: wildcard, Value: raw}}}
	}
	members, err := filemerge.JSONMembers(raw)
	if err != nil {
		return rules{}
	}
	return rules{members}
}

func (r rules) get(key string) json.RawMessage { return member(r.members, key) }

func (r rules) without(key string) []filemerge.JSONMember {
	var out []filemerge.JSONMember
	for _, rule := range r.members {
		if rule.Key != key {
			out = append(out, rule)
		}
	}
	return out
}

// upTo keeps the rules that are not more permissive than limit.
func (r rules) upTo(limit string) rules {
	rank := func(value string) int {
		switch value {
		case denied:
			return 0
		case allowed:
			return 2
		}
		return 1
	}
	var out []filemerge.JSONMember
	for _, rule := range r.members {
		if rank(string(rule.Value)) <= rank(limit) {
			out = append(out, rule)
		}
	}
	return rules{out}
}

func member(members []filemerge.JSONMember, key string) json.RawMessage {
	for _, m := range members {
		if m.Key == key {
			return m.Value
		}
	}
	return nil
}

func rawObject(members []filemerge.JSONMember) json.RawMessage {
	out := []byte{'{'}
	for i, m := range members {
		if i > 0 {
			out = append(out, ',')
		}
		key, _ := json.Marshal(m.Key) // a string always encodes
		out = append(append(append(out, key...), ':'), m.Value...)
	}
	return append(out, '}')
}
