package session

import (
	"context"
	"strings"
	"time"
)

const maxChangeEntries = 200

// ChatChange is one file git reports as different in the chat's folder.
type ChatChange struct {
	// Status is one word: added, modified, deleted, renamed, untracked or conflict.
	Status string `json:"status"`
	Path   string `json:"path"`
}

type chatChanges struct {
	Available bool         `json:"available"`
	Truncated bool         `json:"truncated,omitempty"`
	Changes   []ChatChange `json:"changes"`
}

// changes lists the files git reports as changed in the chat's folder. It only
// reads: no file content, no diff, nothing is written or fetched.
func (c *chat) changes(ctx context.Context) chatChanges {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	output, err := workspaceGit(ctx, c.directory, "status", "--porcelain=v1", "-z", "--untracked-files=normal")
	if err != nil {
		return chatChanges{Changes: []ChatChange{}}
	}
	return parseGitStatus(output)
}

func parseGitStatus(output string) chatChanges {
	result := chatChanges{Available: true, Changes: []ChatChange{}}
	fields := strings.Split(output, "\x00")
	for i := 0; i < len(fields); i++ {
		entry := fields[i]
		if len(entry) < 4 {
			continue
		}
		x, y, path := entry[0], entry[1], entry[3:]
		if x == 'R' || x == 'C' || y == 'R' || y == 'C' {
			i++ // the original name follows as its own field
		}
		if len(result.Changes) >= maxChangeEntries {
			result.Truncated = true
			break
		}
		result.Changes = append(result.Changes, ChatChange{Status: gitStatusWord(x, y), Path: path})
	}
	return result
}

func gitStatusWord(x, y byte) string {
	switch {
	case x == '?' && y == '?':
		return "untracked"
	case x == 'U' || y == 'U' || (x == 'A' && y == 'A') || (x == 'D' && y == 'D'):
		return "conflict"
	case x == 'R' || y == 'R' || x == 'C' || y == 'C':
		return "renamed"
	case x == 'D' || y == 'D':
		return "deleted"
	case x == 'A':
		return "added"
	default:
		return "modified"
	}
}
