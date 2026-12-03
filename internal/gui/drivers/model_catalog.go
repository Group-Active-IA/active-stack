package drivers

import (
	"context"
	"strings"
	"unicode"
)

type EffortOption struct {
	ID          string `json:"id"`
	Description string `json:"description,omitempty"`
}

type ModelOption struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Description   string         `json:"description,omitempty"`
	IsDefault     bool           `json:"isDefault,omitempty"`
	Efforts       []EffortOption `json:"efforts"`
	DefaultEffort string         `json:"defaultEffort,omitempty"`
}

type ModelSelection struct {
	Model  string
	Effort string
}

func (s ModelSelection) Valid() bool {
	if s.Model == "" {
		return s.Effort == ""
	}
	return validOptionID(s.Model) && (s.Effort == "" || validOptionID(s.Effort))
}

func validOptionID(value string) bool {
	return len(value) <= 256 && !strings.ContainsFunc(value, func(c rune) bool {
		return unicode.IsSpace(c) || unicode.IsControl(c)
	})
}

type ModelCatalogDriver interface {
	ListModels(context.Context) ([]ModelOption, error)
	StartWithSelection(context.Context, SessionSpec, ModelSelection) (Session, error)
}
