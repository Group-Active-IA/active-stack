package claude

import (
	"context"
	"fmt"
	"slices"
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
	defer s.configMu.Unlock()
	return drivers.SessionDetails{Model: s.model, Effort: s.effort}
}

// Configure changes the model and/or the effort of the open conversation
// through the CLI's own control requests, so the history is kept. The change
// applies from the next turn on.
func (s *conversation) Configure(ctx context.Context, selection drivers.ModelSelection) error {
	if !selection.Valid() || (selection.Model == "" && selection.Effort == "") ||
		(selection.Model != "" && !slices.Contains(preferences.Models("claude"), selection.Model)) ||
		(selection.Effort != "" && !slices.Contains(preferences.Efforts("claude"), selection.Effort)) {
		return drivers.ErrInvalid
	}
	if selection.Effort != "" {
		body := map[string]any{"subtype": "apply_flag_settings", "settings": map[string]any{"effortLevel": selection.Effort}}
		if err := s.control(ctx, body); err != nil {
			return err
		}
		s.configMu.Lock()
		s.effort = selection.Effort
		s.configMu.Unlock()
	}
	if selection.Model != "" {
		if err := s.control(ctx, map[string]any{"subtype": "set_model", "model": selection.Model}); err != nil {
			return err
		}
		s.configMu.Lock()
		s.model = selection.Model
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
		reply <- nil
		return
	}
	reply <- drivers.ErrInvalid
}
