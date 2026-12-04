package codex

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const modelPageLimit = 16

type nativeModel struct {
	Model                     string
	DisplayName               string
	Description               string
	Hidden                    bool
	IsDefault                 bool
	DefaultReasoningEffort    string
	SupportedReasoningEfforts []struct {
		ReasoningEffort string
		Description     string
	}
}

func (d Driver) ListModels(ctx context.Context) ([]drivers.ModelOption, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	client, err := d.connect(ctx, os.TempDir(), nil, chatPolicy{})
	if err != nil {
		return nil, err
	}
	defer client.Close()
	models := []drivers.ModelOption{}
	seenModels := make(map[string]bool)
	seenCursors := make(map[string]bool)
	cursor := ""
	for range modelPageLimit {
		params := map[string]any{"limit": 100, "includeHidden": false}
		if cursor != "" {
			params["cursor"] = cursor
		}
		var page struct {
			Data       []nativeModel
			NextCursor string
		}
		if err := client.request(ctx, "model/list", params, &page); err != nil {
			return nil, err
		}
		if page.Data == nil {
			return nil, drivers.ErrProtocol
		}
		for _, raw := range page.Data {
			if raw.Hidden || raw.Model == "" || seenModels[raw.Model] || !(drivers.ModelSelection{Model: raw.Model}).Valid() {
				continue
			}
			seenModels[raw.Model] = true
			models = append(models, raw.option())
		}
		if page.NextCursor == "" {
			return models, nil
		}
		if seenCursors[page.NextCursor] {
			break
		}
		cursor = page.NextCursor
		seenCursors[cursor] = true
	}
	return nil, drivers.ErrProtocol
}

func (raw nativeModel) option() drivers.ModelOption {
	option := drivers.ModelOption{
		ID: raw.Model, Name: strings.TrimSpace(raw.DisplayName), Description: raw.Description,
		IsDefault: raw.IsDefault, Efforts: []drivers.EffortOption{},
	}
	if option.Name == "" {
		option.Name = option.ID
	}
	seen := make(map[string]bool)
	for _, effort := range raw.SupportedReasoningEfforts {
		id := effort.ReasoningEffort
		if id == "" || seen[id] || !(drivers.ModelSelection{Model: raw.Model, Effort: id}).Valid() {
			continue
		}
		seen[id] = true
		option.Efforts = append(option.Efforts, drivers.EffortOption{ID: id, Description: effort.Description})
	}
	if seen[raw.DefaultReasoningEffort] {
		option.DefaultEffort = raw.DefaultReasoningEffort
	}
	return option
}
