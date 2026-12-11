package codex

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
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
	const limit = max(maxHistoryWireLine, maxWireWithImages, maxWireWithGeneratedImage)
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

func (c *conversation) expectsLargeHistoryReply(msg rpcMessage) bool {
	var id int64
	if msg.Method != "" || len(msg.Result) == 0 || json.Unmarshal(msg.ID, &id) != nil || id == 0 {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.waiting[id].history
}
