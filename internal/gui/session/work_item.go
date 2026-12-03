package session

import "strings"

// WorkItem labels a session with delivery metadata. It does not control how
// the agent is launched or which operations the agent may perform.
type WorkItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Mode  string `json:"mode,omitempty"`
}

func (item *WorkItem) validated() (WorkItem, error) {
	if item == nil {
		return WorkItem{}, nil
	}
	if strings.TrimSpace(item.ID) == "" || len(item.ID) > 128 || strings.ContainsAny(item.ID, "\r\n\x00") ||
		strings.TrimSpace(item.Title) == "" || len(item.Title) > 1024 || strings.ContainsAny(item.Title, "\r\n\x00") ||
		(item.Mode != "" && item.Mode != "SDD" && item.Mode != "ODD") {
		return WorkItem{}, ErrInvalid
	}
	return *item, nil
}
