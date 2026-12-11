package session

import (
	"context"
	"errors"
	"slices"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

var errInvalidModel = errors.New("invalid chat model selection")

func (m *Manager) chatModelCatalog(agent string) drivers.ModelCatalogDriver {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil
	}
	driver := m.drivers[agent]
	catalog, ok := driver.(drivers.ModelCatalogDriver)
	if !ok || !driver.Capabilities().Chat {
		return nil
	}
	return catalog
}

func (m *Manager) listChatModels(ctx context.Context, catalog drivers.ModelCatalogDriver) ([]drivers.ModelOption, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	select {
	case m.modelReads <- struct{}{}:
		defer func() { <-m.modelReads }()
		return catalog.ListModels(ctx)
	default:
		return nil, ErrBusy
	}
}

func (m *Manager) readChatModelCatalog(ctx context.Context, project, agent string) ([]drivers.ModelOption, error) {
	if project == "" || agent != string(model.AgentCodex) {
		return nil, ErrInvalid
	}
	root, err := m.resolver.OpenProject(project)
	if err != nil {
		return nil, ErrUnavailable
	}
	_ = root.Close()
	catalog := m.chatModelCatalog(agent)
	if catalog == nil {
		return nil, ErrUnavailable
	}
	return m.listChatModels(ctx, catalog)
}

func (m *Manager) validateChatModel(ctx context.Context, agent string, selection drivers.ModelSelection) error {
	if selection == (drivers.ModelSelection{}) {
		return nil
	}
	if !selection.Valid() {
		return errInvalidModel
	}
	if agent != string(model.AgentCodex) {
		// Going back to the default is a live change only Claude answers.
		back := func(value string) bool { return agent == string(model.AgentClaude) && value == drivers.DefaultChoice }
		if !(back(selection.Model) || validSessionModel(agent, selection.Model)) ||
			(selection.Effort != "" && !back(selection.Effort) && !slices.Contains(preferences.Efforts(agent), selection.Effort)) {
			return errInvalidModel
		}
		return nil
	}
	if selection.Model == drivers.DefaultChoice || selection.Effort == drivers.DefaultChoice {
		return errInvalidModel
	}
	if selection.Model == "" {
		return errInvalidModel // a Codex effort belongs to a model of the catalog
	}
	catalog := m.chatModelCatalog(agent)
	if catalog == nil {
		return errInvalidModel
	}
	options, err := m.listChatModels(ctx, catalog)
	if errors.Is(err, ErrBusy) {
		return ErrBusy
	}
	if err != nil {
		return classifyChatStartFailure(err)
	}
	for _, option := range options {
		if option.ID == selection.Model && (selection.Effort == "" ||
			slices.ContainsFunc(option.Efforts, func(effort drivers.EffortOption) bool { return effort.ID == selection.Effort })) {
			return nil
		}
	}
	return errInvalidModel
}

// configureChat changes the model or effort of an open chat. Only drivers that
// can do it keep the history say yes; for the others nothing changes.
func (m *Manager) configureChat(ctx context.Context, c *chat, selection drivers.ModelSelection) error {
	live, ok := c.session.(drivers.ConfigurableSession)
	if !ok {
		return drivers.ErrUnsupported
	}
	if selection == (drivers.ModelSelection{}) {
		return errInvalidModel
	}
	if err := m.validateChatModel(ctx, c.agent, selection); err != nil {
		return err
	}
	return live.Configure(ctx, selection)
}
