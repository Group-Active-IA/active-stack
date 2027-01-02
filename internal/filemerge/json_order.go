package filemerge

import (
	"bytes"
	"encoding/json"
	"sort"
	"strconv"
)

// JSONMember is one key of a JSON object, in the order of the file.
type JSONMember struct {
	Key   string
	Value json.RawMessage
}

// JSONMembers lists the members of a JSON object in order. It accepts what
// ParseJSONObject accepts. A repeated key keeps its first place and its last
// value, as JavaScript does.
func JSONMembers(raw []byte) ([]JSONMember, error) {
	dec := json.NewDecoder(bytes.NewReader(plainJSON(raw)))
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	var members []JSONMember
	index := map[string]int{}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := token.(string)
		if !ok {
			return nil, &json.UnmarshalTypeError{Value: "array"}
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil, err
		}
		if i, seen := index[key]; seen {
			members[i].Value = value
			continue
		}
		index[key] = len(members)
		members = append(members, JSONMember{Key: key, Value: value})
	}
	return members, nil
}

func plainJSON(raw []byte) []byte {
	raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	if json.Valid(raw) {
		return raw
	}
	return normalizeJSON(raw)
}

// MarshalLike encodes value with two-space indentation and the key order of the
// first model. Keys that it does not have go last (in place if it was sorted), except inside a
// "__replace__" of a later model, which brings its own order. In some files the
// order has a meaning: the last matching permission rule of OpenCode wins.
func MarshalLike(value map[string]any, models ...[]byte) ([]byte, error) {
	raw := make([]json.RawMessage, len(models))
	for i, model := range models {
		raw[i] = model
	}
	var compact bytes.Buffer
	if err := writeLike(&compact, value, raw); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, compact.Bytes(), "", "  "); err != nil {
		return nil, err
	}
	return append(out.Bytes(), '\n'), nil
}

func writeLike(out *bytes.Buffer, value any, models []json.RawMessage) error {
	switch v := value.(type) {
	case map[string]any:
		return writeObjectLike(out, v, models)
	case []any:
		// Arrays are never merged: the last model that has one is its source.
		var items []json.RawMessage
		for _, model := range models {
			var found []json.RawMessage
			if json.Unmarshal(model, &found) == nil && len(found) == len(v) {
				items = found
			}
		}
		out.WriteByte('[')
		for i, item := range v {
			if i > 0 {
				out.WriteByte(',')
			}
			var model []json.RawMessage
			if i < len(items) {
				model = items[i : i+1]
			}
			if err := writeLike(out, item, model); err != nil {
				return err
			}
		}
		out.WriteByte(']')
		return nil
	default:
		encoded, err := json.Marshal(v)
		out.Write(encoded)
		return err
	}
}

func writeObjectLike(out *bytes.Buffer, value map[string]any, models []json.RawMessage) error {
	var keys []string
	children := map[string][]json.RawMessage{}
	for i, model := range models {
		if len(bytes.TrimSpace(model)) == 0 || bytes.TrimSpace(plainJSON(model))[0] != '{' {
			continue
		}
		members, err := JSONMembers(model)
		if err != nil {
			continue
		}
		for _, member := range members {
			if _, ok := value[member.Key]; !ok {
				continue
			}
			if i == 0 {
				keys = append(keys, member.Key)
			}
			if replacement, ok := replacementOf(member.Value); ok {
				children[member.Key] = []json.RawMessage{replacement}
			} else {
				if i > 0 && len(children[member.Key]) == 0 {
					children[member.Key] = []json.RawMessage{nil} // new: no first model
				}
				children[member.Key] = append(children[member.Key], member.Value)
			}
		}
	}
	ordered := make(map[string]bool, len(keys))
	for _, key := range keys {
		ordered[key] = true
	}
	var rest []string
	for key := range value {
		if !ordered[key] {
			rest = append(rest, key)
		}
	}
	// An object that is already sorted stays sorted with its new keys.
	if sort.StringsAreSorted(keys) {
		keys, rest = append(keys, rest...), nil
		sort.Strings(keys)
	}
	sort.Strings(rest)

	out.WriteByte('{')
	for i, key := range append(keys, rest...) {
		if i > 0 {
			out.WriteByte(',')
		}
		name, err := json.Marshal(key)
		if err != nil {
			return err
		}
		out.Write(name)
		out.WriteByte(':')
		if err := writeLike(out, value[key], children[key]); err != nil {
			return err
		}
	}
	out.WriteByte('}')
	return nil
}

// replacementOf is asSentinel for text.
func replacementOf(raw json.RawMessage) (json.RawMessage, bool) {
	if !bytes.Contains(raw, []byte(strconv.Quote(replacesentinel))) {
		return nil, false
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(raw, &object) != nil || len(object) != 1 {
		return nil, false
	}
	value, ok := object[replacesentinel]
	return value, ok
}
