package drivers

import (
	"context"
	"errors"
	"time"
)

var ErrSavedThreadNotFound = errors.New("saved agent thread not found")

// SavedThread is metadata from the agent's own, opt-in history.
type SavedThread struct {
	ID, Directory, Branch, Preview string
	Modified                       time.Time
}

type SavedThreadPage struct {
	Threads []SavedThread
	Cursor  string
}

type SavedHistoryPage struct {
	Events []Event
	Cursor string
}

// SavedThreads is a read-only connection to an agent's saved threads.
// History returns text messages from newest to oldest.
type SavedThreads interface {
	List(context.Context, []string, string) (SavedThreadPage, error)
	Get(context.Context, string) (SavedThread, error)
	History(context.Context, string, string) (SavedHistoryPage, error)
	Close() error
}

type SavedThreadDriver interface {
	OpenSavedThreads(ctx context.Context, directory, projectID string) (SavedThreads, error)
}

// HistoryModelSession takes the model the resumed conversation last used, as
// read from its saved history, until the agent itself reports one.
type HistoryModelSession interface {
	LearnHistoryModel(model string)
}

type SavedThreadSession interface {
	SavedThreadID() string
	SavedHistory() []Event
}
