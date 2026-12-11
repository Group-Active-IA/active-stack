package claude

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
)

// configureTimeout bounds the wait for the CLI to confirm a live change.
const configureTimeout = 10 * time.Second

// Details reports what the chat uses now. Values appear only after the CLI
// accepted them, so the screen never shows a model the process is not using.
func (s *conversation) Details() drivers.SessionDetails {
	s.configMu.Lock()
	details := drivers.SessionDetails{Provider: s.provider, Model: s.model, Effort: s.effort, ResolvedModel: s.resolved}
	if details.ResolvedModel == "" && s.model == "" {
		details.ResolvedModel = s.defaultModel
	}
	resolved, alias := details.ResolvedModel, s.model
	s.configMu.Unlock()
	if details.Effort == "" {
		details.DefaultEffort = s.defaults.get(resolved, alias)
	}
	return details
}

// learnModel keeps the model the CLI says it uses (init message).
func (s *conversation) learnModel(model string) {
	if model == "" || len(model) > 64 || !modelValue.MatchString(strings.TrimSuffix(model, "[1m]")) {
		return
	}
	s.configMu.Lock()
	s.resolved = model
	s.configMu.Unlock()
}

// learnDefaultModel keeps what the "default" alias stands for, from the list
// the CLI reports when the chat starts.
func (s *conversation) learnDefaultModel(reported []wireModel) {
	for _, m := range reported {
		if m.Value == "default" && modelValue.MatchString(m.Resolved) {
			s.configMu.Lock()
			s.defaultModel = m.Resolved
			s.configMu.Unlock()
		}
	}
}

// Configure changes the model and/or the effort of the open conversation
// through the CLI's own control requests, so the history is kept. The change
// applies from the next turn on.
func (s *conversation) Configure(ctx context.Context, selection drivers.ModelSelection) error {
	resetModel, resetEffort := selection.Model == drivers.DefaultChoice, selection.Effort == drivers.DefaultChoice
	if !selection.Valid() || (selection.Model == "" && selection.Effort == "") ||
		(selection.Model != "" && !resetModel && !slices.Contains(preferences.Models("claude"), selection.Model)) ||
		(selection.Effort != "" && !resetEffort && !slices.Contains(preferences.Efforts("claude"), selection.Effort)) {
		return drivers.ErrInvalid
	}
	if selection.Effort != "" {
		// Verified with Claude Code 2.1.319: effortLevel null returns to the
		// configured default and the next request goes out with it.
		var level any = selection.Effort
		if resetEffort {
			level = nil
		}
		body := map[string]any{"subtype": "apply_flag_settings", "settings": map[string]any{"effortLevel": level}}
		if err := s.control(ctx, body); err != nil {
			return err
		}
		s.configMu.Lock()
		s.effort = selection.Effort
		if resetEffort {
			s.effort = ""
		}
		s.configMu.Unlock()
	}
	if selection.Model != "" {
		// "default" is accepted by set_model: the CLI answers with the model it stands for.
		if err := s.control(ctx, map[string]any{"subtype": "set_model", "model": selection.Model}); err != nil {
			return err
		}
		s.configMu.Lock()
		s.model = selection.Model
		if resetModel {
			s.model = ""
		}
		s.configMu.Unlock()
	}
	return nil
}

func (s *conversation) control(ctx context.Context, request map[string]any) error {
	reply := make(chan error, 1)
	s.configMu.Lock()
	s.changes++
	id := fmt.Sprintf("config-%d", s.changes)
	s.waiters[id] = reply
	s.configMu.Unlock()
	defer func() {
		s.configMu.Lock()
		delete(s.waiters, id)
		s.configMu.Unlock()
	}()
	if err := s.enqueue(map[string]any{"type": "control_request", "request_id": id, "request": request}); err != nil {
		return err
	}
	timer := time.NewTimer(configureTimeout)
	defer timer.Stop()
	select {
	case err := <-reply:
		return err
	case <-ctx.Done():
		return ctx.Err()
	case <-s.ctx.Done():
		return drivers.ErrClosed
	case <-timer.C:
		return drivers.ErrUnavailable
	}
}

// answered hands the CLI's reply to whoever asked for the change.
func (s *conversation) answered(e wireEvent) {
	s.configMu.Lock()
	reply := s.waiters[e.Response.RequestID]
	s.configMu.Unlock()
	if reply == nil {
		return
	}
	if e.Response.Subtype == "success" {
		if model := e.Response.Body.Model; model != "" && strings.HasPrefix(e.Response.RequestID, "config-") {
			s.learnModel(model)
		}
		reply <- nil
		return
	}
	reply <- drivers.ErrInvalid
}
