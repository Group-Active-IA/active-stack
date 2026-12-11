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
	events, _ := readHistoryModel(root, id)
	return events
}

// compactedRole marks, inside the message list, where Claude compacted the
// conversation; it becomes a neutral marker, never the summary text.
const compactedRole = "compacted"

// readHistoryModel also returns the model of the last assistant message of the
// conversation (never the CLI's own "<synthetic>" ones): Claude Code continues
// with it when the conversation is resumed, and its init event only arrives
// after the first new message.
func readHistoryModel(root *os.Root, id string) ([]drivers.Event, string) {
	if !agentSessionPattern.MatchString(id) {
		return nil, ""
	}
	file, err := root.Open(id + ".jsonl")
	if err != nil {
		return nil, ""
	}
	defer file.Close()
	var messages []TranscriptMessage
	lastModel := ""
	reader := bufio.NewReaderSize(file, 64<<10)
	for lines := 0; lines < maxTranscriptLines; lines++ {
		line, err := readBoundedLine(reader, maxTranscriptLine)
		if len(line) > 0 {
			var flags struct {
				Type        string `json:"type"`
				Subtype     string `json:"subtype"`
				Sidechain   bool   `json:"isSidechain"`
				Meta        bool   `json:"isMeta"`
				Summary     bool   `json:"isCompactSummary"`
				VisibleOnly bool   `json:"isVisibleInTranscriptOnly"`
				Message     struct {
					Model string `json:"model"`
				} `json:"message"`
			}
			if json.Unmarshal(line, &flags) == nil && !flags.Sidechain {
				switch {
				case flags.Type == "system" && flags.Subtype == "compact_boundary":
					// The boundary is marked meta by the CLI: read it before that filter.
					messages = append(messages, TranscriptMessage{Role: compactedRole})
				case flags.Meta || flags.Summary || flags.VisibleOnly:
					// The summary of a compaction is not something the person said.
				default:
					if flags.Type == "assistant" && flags.Message.Model != "" && flags.Message.Model != "<synthetic>" {
						lastModel = flags.Message.Model
					}
					if message, ok := transcriptMessage(line); ok {
						messages = append(messages, message)
					}
				}
			}
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				return nil, ""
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
		switch message.Role {
		case "assistant":
			kind = "assistant.completed"
		case compactedRole:
			kind = "history.compacted"
		}
		events = append(events, drivers.Event{Type: kind, Text: message.Text, History: true, HistoryImage: message.HistoryImage})
	}
	return events, lastModel
}
