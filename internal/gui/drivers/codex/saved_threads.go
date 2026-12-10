package codex

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	savedThreadSourcePrefix = "active-stack-gui-"
	savedThreadPageSize     = 12
	savedItemPageSize       = 12
	savedCursorMaxBytes     = 8 << 10
	savedPageTimeout        = 2 * time.Second
	replayTimeout           = 3 * time.Second
	replayPageLimit         = 20
	replayMessageLimit      = 100
	replayByteLimit         = 128 << 10
)

var savedThreadIDPattern = regexp.MustCompile(`(?i)^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)

type nativeSavedThread struct {
	ID, Cwd, Preview, Name, ThreadSource string
	ParentThreadID, AttachedToThreadID   string
	Ephemeral                            *bool
	UpdatedAt                            int64
	GitInfo                              struct{ Branch string }
}

func projectSavedSource(projectID string) string {
	if projectID == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("active-stack:codex-saved-thread:v1\x00" + projectID))
	return savedThreadSourcePrefix + hex.EncodeToString(sum[:16])
}

func (t nativeSavedThread) isSaved(source string) bool {
	return source != "" && t.ThreadSource == source && t.Ephemeral != nil && !*t.Ephemeral &&
		t.ParentThreadID == "" && t.AttachedToThreadID == "" && savedThreadIDPattern.MatchString(t.ID) &&
		filepath.IsAbs(t.Cwd)
}

func (t nativeSavedThread) savedThread() drivers.SavedThread {
	preview := t.Name
	if strings.TrimSpace(preview) == "" {
		preview = t.Preview
	}
	return drivers.SavedThread{
		ID: t.ID, Directory: t.Cwd, Branch: t.GitInfo.Branch, Modified: time.Unix(t.UpdatedAt, 0).UTC(),
		Preview: boundedSavedText(strings.Join(strings.Fields(preview), " "), 240),
	}
}

func unchangedDirectory(directory string) bool {
	resolved, err := filepath.EvalSymlinks(directory)
	return err == nil && resolved == directory
}

func (d Driver) OpenSavedThreads(ctx context.Context, directory, projectID string) (drivers.SavedThreads, error) {
	if projectID == "" {
		return nil, drivers.ErrInvalid
	}
	client, err := d.connect(ctx, directory, false)
	if err != nil {
		return nil, err
	}
	client.savedSource = projectSavedSource(projectID)
	return client, nil
}

func (c *conversation) SavedThreadID() string { return c.savedID }

func (c *conversation) SavedHistory() []drivers.Event { return slices.Clone(c.history) }

func (c *conversation) Get(ctx context.Context, id string) (drivers.SavedThread, error) {
	if c.savedSource == "" || !savedThreadIDPattern.MatchString(id) {
		return drivers.SavedThread{}, drivers.ErrSavedThreadNotFound
	}
	var result struct{ Thread nativeSavedThread }
	if err := c.request(ctx, "thread/read", map[string]any{"threadId": id, "includeTurns": false}, &result); err != nil {
		var failure *rpcFailure
		if errors.As(err, &failure) && failure.Code == -32600 && failure.Message == "thread not loaded: "+id {
			return drivers.SavedThread{}, drivers.ErrSavedThreadNotFound
		}
		return drivers.SavedThread{}, err
	}
	if result.Thread.ID != id || !result.Thread.isSaved(c.savedSource) {
		return drivers.SavedThread{}, drivers.ErrSavedThreadNotFound
	}
	return result.Thread.savedThread(), nil
}

func (c *conversation) List(ctx context.Context, directories []string, cursor string) (drivers.SavedThreadPage, error) {
	if c.savedSource == "" || len(directories) == 0 || len(cursor) > savedCursorMaxBytes || slices.ContainsFunc(directories, func(dir string) bool {
		return !filepath.IsAbs(dir)
	}) {
		return drivers.SavedThreadPage{}, drivers.ErrInvalid
	}
	// The currently supported App Server records these sessions as vscode.
	// The separate threadSource marker identifies Active Stack's saved chats.
	params := map[string]any{
		"cwd": directories, "sourceKinds": []string{"vscode", "appServer"},
		"limit": savedThreadPageSize, "sortKey": "updated_at", "modelProviders": []string{},
	}
	if cursor != "" {
		params["cursor"] = cursor
	}
	var result struct {
		Data       []nativeSavedThread
		NextCursor string
	}
	if err := c.request(ctx, "thread/list", params, &result); err != nil {
		return drivers.SavedThreadPage{}, err
	}
	if result.Data == nil || len(result.Data) > savedThreadPageSize || invalidNextCursor(result.NextCursor, cursor) {
		return drivers.SavedThreadPage{}, drivers.ErrProtocol
	}
	page := drivers.SavedThreadPage{Threads: []drivers.SavedThread{}, Cursor: result.NextCursor}
	seen := make(map[string]bool)
	for _, thread := range result.Data {
		if seen[thread.ID] || !savedThreadIDPattern.MatchString(thread.ID) || !slices.Contains(directories, thread.Cwd) {
			continue
		}
		seen[thread.ID] = true
		// The native list summary can omit threadSource even for tagged
		// threads. Read the metadata without loading its turns before showing it.
		saved, err := c.Get(ctx, thread.ID)
		if errors.Is(err, drivers.ErrSavedThreadNotFound) {
			continue
		}
		if err != nil {
			return drivers.SavedThreadPage{}, err
		}
		if saved.Directory == thread.Cwd {
			page.Threads = append(page.Threads, saved)
		}
	}
	return page, nil
}

// History reads one descending page. The caller checks project ownership
// before reading. It receives text and image indicators without copying the media.
func (c *conversation) History(ctx context.Context, id, cursor string) (drivers.SavedHistoryPage, error) {
	if len(cursor) > savedCursorMaxBytes {
		return drivers.SavedHistoryPage{}, drivers.ErrInvalid
	}
	if _, err := c.Get(ctx, id); err != nil {
		return drivers.SavedHistoryPage{}, err
	}
	return c.historyPage(ctx, id, cursor)
}

type nativeHistoryItem struct {
	ID, Type, Text string
	Content        []struct{ Type, Text string }
}

func (item nativeHistoryItem) event() (drivers.Event, bool) {
	event := drivers.Event{ID: item.ID, History: true}
	switch item.Type {
	case "userMessage":
		event.Type = "user.message"
		var text []string
		for _, part := range item.Content {
			switch part.Type {
			case "text":
				if part.Text != "" {
					text = append(text, part.Text)
				}
			case "image", "localImage":
				event.HistoryImage = true
			}
		}
		event.Text = strings.Join(text, "\n")
	case "agentMessage":
		event.Type = "assistant.completed"
		event.Text = item.Text
	default:
		return drivers.Event{}, false
	}
	if !event.HistoryImage && strings.TrimSpace(event.Text) == "" {
		return drivers.Event{}, false
	}
	return event, true
}

func (c *conversation) historyPage(ctx context.Context, id, cursor string) (drivers.SavedHistoryPage, error) {
	page, _, err := c.readHistoryPage(ctx, id, cursor, savedItemPageSize)
	return page, err
}

func (c *conversation) readHistoryPage(ctx context.Context, id, cursor string, limit int) (drivers.SavedHistoryPage, int, error) {
	params := map[string]any{"threadId": id, "sortDirection": "desc"}
	if cursor != "" {
		params["cursor"] = cursor
	}
	var result struct {
		Data       []struct{ Item nativeHistoryItem }
		NextCursor string
	}
	ctx, cancel := context.WithTimeout(ctx, savedPageTimeout)
	defer cancel()
	for {
		params["limit"] = limit
		err := c.request(ctx, historyItemsMethod, params, &result)
		if err == nil {
			break
		}
		if !errors.Is(err, errOversizedHistory) || limit == 1 {
			return drivers.SavedHistoryPage{}, limit, err
		}
		limit /= 2
	}
	if result.Data == nil || len(result.Data) > limit || invalidNextCursor(result.NextCursor, cursor) {
		return drivers.SavedHistoryPage{}, limit, drivers.ErrProtocol
	}
	page := drivers.SavedHistoryPage{Events: []drivers.Event{}, Cursor: result.NextCursor}
	remaining := replayByteLimit
	for _, entry := range result.Data {
		if event, ok := entry.Item.event(); ok {
			if remaining < len("…") {
				event.Text = ""
			} else {
				event.Text = boundedSavedText(event.Text, remaining)
			}
			remaining -= len(event.Text)
			if event.HistoryImage || event.Text != "" {
				page.Events = append(page.Events, event)
			}
		}
	}
	return page, limit, nil
}

func invalidNextCursor(next, current string) bool {
	return len(next) > savedCursorMaxBytes || (next != "" && next == current)
}

func boundedSavedText(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	const suffix = "…"
	return strings.ToValidUTF8(text[:limit-len(suffix)], "") + suffix
}

func (c *conversation) recentHistory(ctx context.Context, id string) ([]drivers.Event, error) {
	ctx, cancel := context.WithTimeout(ctx, replayTimeout)
	defer cancel()
	var history []drivers.Event
	var replayErr error
	remaining, cursor := replayByteLimit, ""
	limit := savedItemPageSize
	seenCursors := make(map[string]bool)
	seenIDs := make(map[string]bool)
	for range replayPageLimit {
		page, usedLimit, err := c.readHistoryPage(ctx, id, cursor, limit)
		limit = usedLimit
		if err != nil {
			replayErr = err
			break
		}
		for _, event := range page.Events {
			if event.ID != "" && seenIDs[event.ID] {
				continue
			}
			event.Text = boundedSavedText(event.Text, remaining)
			seenIDs[event.ID] = true
			remaining -= len(event.Text)
			history = append(history, event)
			if len(history) >= replayMessageLimit || remaining < len("…") {
				break
			}
		}
		if page.Cursor == "" || len(history) >= replayMessageLimit || remaining < len("…") {
			break
		}
		if seenCursors[page.Cursor] {
			replayErr = drivers.ErrProtocol
			break
		}
		cursor = page.Cursor
		seenCursors[cursor] = true
	}
	slices.Reverse(history)
	return history, replayErr
}

var _ drivers.SavedThreads = (*conversation)(nil)
