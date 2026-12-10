package codex

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const historyItemsMethod = "thread/items/list"

// A history page may include several MiB of tool output or image data. Only
// replies to an outstanding history request get the extra space. Other RPCs
// and notifications continue to use the normal protocol bound.
const maxHistoryWireLine = 16 << 20

var errOversizedHistory = errors.New("Codex history reply exceeds its wire limit")

// Keep only the start of excess frames while draining them. Codex emits the
// response identifier before its result, so we can retry just that request.
func readCodexWireLine(reader *bufio.Reader) (line []byte, tooLong bool, err error) {
	const limit = max(maxHistoryWireLine, maxWireWithImages)
	const headerLimit = 4096
	for {
		chunk, more, readErr := reader.ReadLine()
		if readErr != nil {
			return line, tooLong, readErr
		}
		if !tooLong {
			if len(line)+len(chunk) > limit {
				line = bytes.Clone(line[:min(len(line), headerLimit)])
				tooLong = true
			} else {
				line = append(line, chunk...)
			}
		}
		if !more {
			return line, tooLong, nil
		}
	}
}

func oversizedResultID(prefix []byte) int64 {
	decoder := json.NewDecoder(bytes.NewReader(prefix))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return 0
	}
	var id int64
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return 0
		}
		switch key {
		case "id":
			if decoder.Decode(&id) != nil {
				return 0
			}
		case "jsonrpc":
			var version string
			if decoder.Decode(&version) != nil {
				return 0
			}
		case "result":
			return id
		default:
			return 0
		}
	}
	return 0
}

func (c *conversation) reportOversizedHistory(prefix []byte) bool {
	id := oversizedResultID(prefix)
	c.mu.Lock()
	defer c.mu.Unlock()
	if pending, ok := c.waiting[id]; ok && pending.history {
		pending.reply <- rpcMessage{oversizedHistory: true}
		delete(c.waiting, id)
		return true
	}
	return false
}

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
	if tooLong && c.reportOversizedHistory(line) {
		return
	}
	var msg rpcMessage
	if !tooLong && len(line) > drivers.MaxWireLine && !c.expectsLargeHistoryReply(line) {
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
