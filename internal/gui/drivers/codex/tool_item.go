package codex

import "strconv"

// toolItemEventID correlates a Codex tool item within its turn.
func toolItemEventID(n notification) string {
	if n.Item.ID == "" || len(n.Item.ID) > 128 || n.TurnID == "" || len(n.TurnID) > 128 {
		return ""
	}
	return n.Item.Type + ":" + strconv.Itoa(len(n.TurnID)) + ":" + n.TurnID + n.Item.ID
}
