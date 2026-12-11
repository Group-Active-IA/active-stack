package session

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// Limits of the history shown when a saved conversation is resumed.
const (
	maxHistoryMessages = 100
	maxHistoryText     = 128 << 10
)

// readHistory returns the last messages of a saved conversation as chat events
// marked History. Only text of the person and the agent is kept: no tool
// inputs, results or reasoning, and nothing outside the project's folder.
func readHistory(root *os.Root, id string) []drivers.Event {
	if !agentSessionPattern.MatchString(id) {
		return nil
	}
	file, err := root.Open(id + ".jsonl")
	if err != nil {
		return nil
	}
	defer file.Close()
	var messages []TranscriptMessage
	reader := bufio.NewReaderSize(file, 64<<10)
	for lines := 0; lines < maxTranscriptLines; lines++ {
		line, err := readBoundedLine(reader, maxTranscriptLine)
		if len(line) > 0 {
			var flags struct {
				Sidechain bool `json:"isSidechain"`
				Meta      bool `json:"isMeta"`
			}
			if json.Unmarshal(line, &flags) == nil && !flags.Sidechain && !flags.Meta {
				if message, ok := transcriptMessage(line); ok {
					messages = append(messages, message)
				}
			}
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				return nil
			}
			break
		}
	}
	if len(messages) > maxHistoryMessages {
		messages = messages[len(messages)-maxHistoryMessages:]
	}
	total, start := 0, len(messages)
	for start > 0 && total+len(messages[start-1].Text) <= maxHistoryText {
		start--
		total += len(messages[start].Text)
	}
	events := make([]drivers.Event, 0, len(messages)-start)
	for _, message := range messages[start:] {
		kind := "user.message"
		if message.Role == "assistant" {
			kind = "assistant.completed"
		}
		events = append(events, drivers.Event{Type: kind, Text: message.Text, History: true, HistoryImage: message.HistoryImage})
	}
	return events
}
