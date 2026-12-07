package session

import (
	"context"
	"io"
	"strings"
	"time"
)

// maxReviewBytes bounds the diff kept in memory and sent to the page.
const maxReviewBytes = 256 << 10

// chatReview is the read-only review of what changed in the chat's folder
// compared with the last commit.
type chatReview struct {
	Available bool   `json:"available"`
	Truncated bool   `json:"truncated,omitempty"`
	Diff      string `json:"diff"`
}

// review runs one fixed, read-only git diff in the chat's folder. No argument
// comes from the request: the folder is the one the session was opened in.
func (c *chat) review(ctx context.Context) chatReview {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := workspaceGitCommand(ctx, c.directory, "diff", "--no-ext-diff", "--no-textconv", "--no-color", "--unified=3", "HEAD", "--")
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return chatReview{}
	}
	data, _ := io.ReadAll(io.LimitReader(out, maxReviewBytes+1))
	truncated := len(data) > maxReviewBytes
	if truncated {
		data = data[:maxReviewBytes]
		cancel() // stop git; the rest would not be shown anyway
	}
	err = cmd.Wait()
	if err != nil && !truncated {
		return chatReview{}
	}
	return chatReview{Available: true, Truncated: truncated, Diff: strings.ToValidUTF8(string(data), "")}
}
