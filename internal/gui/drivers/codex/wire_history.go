package codex

import (
	"encoding/json"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const historyItemsMethod = "thread/items/list"

// A history page may include several MiB of tool output or image data. Only
// replies to an outstanding history request get the extra space. Other RPCs
// and notifications continue to use the normal protocol bound.
const maxHistoryWireLine = 16 << 20

func (c *conversation) expectsLargeHistoryReply(line []byte) bool {
	var header struct {
		ID     int64
		Method string
	}
	if json.Unmarshal(line, &header) != nil || header.ID == 0 || header.Method != "" {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.waiting[header.ID].history
}

func (c *conversation) receiveWireLine(line []byte, tooLong bool) {
	var msg rpcMessage
	if len(line) > drivers.MaxWireLine && !c.expectsLargeHistoryReply(line) {
		if len(line) <= maxWireWithImages && ignoresOversizedEcho(line) {
			return
		}
		tooLong = true
	}
	if tooLong || (len(line) != 0 && json.Unmarshal(line, &msg) != nil) {
		c.mu.Lock()
		c.emit(drivers.Event{Type: "protocol.warning"})
		c.mu.Unlock()
		return
	}
	if len(line) != 0 {
		c.receive(msg)
	}
}
