package codex

import (
	"strconv"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func commandEventID(n notification) string {
	if n.Item.Type != "commandExecution" || n.TurnID == "" || n.Item.ID == "" ||
		len(n.TurnID) > 128 || len(n.Item.ID) > 128 {
		return ""
	}
	return "codex-command:" + strconv.Itoa(len(n.TurnID)) + ":" + n.TurnID + n.Item.ID
}

func commandResult(n notification) (drivers.Event, bool) {
	id := commandEventID(n)
	if id == "" {
		return drivers.Event{}, false
	}
	item := n.Item
	switch item.Status {
	case "completed", "failed", "declined":
	default:
		return drivers.Event{}, false
	}
	// The native shell may inherit credentials. Only its structured result is safe
	// to send to the browser. The confined executor is tracked separately.
	return drivers.Event{
		Type: "tool.result", ID: id,
		CommandStatus: item.Status, ExitCode: item.ExitCode, Failed: item.Status != "completed",
	}, true
}
