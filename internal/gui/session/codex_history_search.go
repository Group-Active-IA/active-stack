package session

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	codexNativeCursorLimit = 8 << 10
	codexSavedCursorLimit  = 24 << 10
	codexSearchReadLimit   = 8
)

type codexSavedCursor struct {
	Scope  [32]byte `json:"s"`
	Page   string   `json:"p,omitempty"`
	Thread string   `json:"t,omitempty"`
	Items  string   `json:"i,omitempty"`
}

func decodeCodexSavedCursor(value, project, query, thread string) (codexSavedCursor, error) {
	scope := sha256.Sum256([]byte(project + "\x00" + query + "\x00" + thread))
	if value == "" {
		return codexSavedCursor{Scope: scope}, nil
	}
	if len(value) > codexSavedCursorLimit {
		return codexSavedCursor{}, ErrInvalid
	}
	bytes, err := base64.RawURLEncoding.DecodeString(value)
	var cursor codexSavedCursor
	if err != nil || json.Unmarshal(bytes, &cursor) != nil || cursor.Scope != scope ||
		len(cursor.Page) > codexNativeCursorLimit || len(cursor.Items) > codexNativeCursorLimit || len(cursor.Thread) > 96 {
		return codexSavedCursor{}, ErrInvalid
	}
	return cursor, nil
}

func (c codexSavedCursor) encode() string {
	if c.Page == "" && c.Thread == "" && c.Items == "" {
		return ""
	}
	data, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(data)
}

// searchCodexSavedPage scans one list page and a bounded number of item
// pages. The cursor retains the position in a large thread between requests.
func searchCodexSavedPage(ctx context.Context, reader drivers.SavedThreads, dirs []string, query string, cursor codexSavedCursor) ([]drivers.SavedThread, codexSavedCursor, error) {
	page, err := reader.List(ctx, dirs, cursor.Page)
	if err != nil {
		return nil, codexSavedCursor{}, err
	}
	if page.Cursor != "" && page.Cursor == cursor.Page {
		return nil, codexSavedCursor{}, ErrUnavailable
	}
	first := 0
	if cursor.Thread != "" {
		index := slices.IndexFunc(page.Threads, func(thread drivers.SavedThread) bool { return thread.ID == cursor.Thread })
		if index >= 0 {
			first = index
		} else {
			cursor.Items = ""
		}
	}
	matches := make([]drivers.SavedThread, 0, len(page.Threads))
	reads := 0
	for _, thread := range page.Threads[first:] {
		if !slices.Contains(dirs, thread.Directory) {
			continue
		}
		if query == "" || strings.Contains(strings.ToLower(thread.Branch), query) ||
			strings.Contains(strings.ToLower(thread.Preview), query) {
			matches = append(matches, thread)
			continue
		}
		itemCursor := ""
		if cursor.Thread == thread.ID {
			itemCursor = cursor.Items
		}
		for {
			if reads == codexSearchReadLimit {
				return matches, codexSavedCursor{Scope: cursor.Scope, Page: cursor.Page, Thread: thread.ID, Items: itemCursor}, nil
			}
			if err := ctx.Err(); err != nil {
				return nil, codexSavedCursor{}, err
			}
			items, err := reader.History(ctx, thread.ID, itemCursor)
			reads++
			if errors.Is(err, drivers.ErrSavedThreadNotFound) {
				break
			}
			if err != nil {
				return nil, codexSavedCursor{}, err
			}
			if slices.ContainsFunc(items.Events, func(event drivers.Event) bool {
				return (event.Type == "user.message" || event.Type == "assistant.completed") &&
					strings.Contains(strings.ToLower(event.Text), query)
			}) {
				matches = append(matches, thread)
				break
			}
			if items.Cursor == "" {
				break
			}
			if items.Cursor == itemCursor {
				return nil, codexSavedCursor{}, ErrUnavailable
			}
			itemCursor = items.Cursor
		}
	}
	return matches, codexSavedCursor{Scope: cursor.Scope, Page: page.Cursor}, nil
}
