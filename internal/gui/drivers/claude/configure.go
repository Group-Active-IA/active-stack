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
	undecided := s.resolved == "" && s.model == ""
	chosen := s.model != ""
	s.configMu.Unlock()
	// Nothing chosen and nothing reported yet: show what the configuration makes
	// Claude Code use, not the account default, so the panel does not change at the
	// first turn. With a model chosen it still names the configured one, for
	// "Default (…)" in the menu. Settings are read outside configMu.
	configured := ""
	if undecided || chosen {
		configured = configuredModels.get(s.directory, s.hooks)
	}
	s.configMu.Lock()
	if chosen {
		details.DefaultModel = s.defaultModel
		if id := s.configuredID(configured); id != "" {
			details.DefaultModel = id
		}
	}
	alias := s.model
	if details.ResolvedModel == "" && s.model == "" {
		details.ResolvedModel = s.defaultModel
		if id := s.configuredID(configured); id != "" {
			details.ResolvedModel, alias = id, configured
		}
	}
	// A chosen alias (such as "haiku") stands for the model initialize named.
	if details.ResolvedModel == "" && s.aliasOf[s.model] != "" {
		details.ResolvedModel = s.aliasOf[s.model]
	}
	resolved := details.ResolvedModel
	s.configMu.Unlock()
	// Also with an effort chosen, so the menu can say what "Default" would be.
	if s.reportsEffort(resolved, alias) {
		details.DefaultEffort = s.defaults.get(s.directory, resolved, alias)
	}
	// A model initialize did not report: say what the official table knows, so the
	// panel does not offer an effort the model does not take (Haiku 4.5).
	if !s.reported(resolved, alias) {
		if spec, known := effortForAny(resolved, alias); known {
			supports := spec.supports
			details.SupportsEffort = &supports
			for _, level := range spec.levels {
				details.Efforts = append(details.Efforts, drivers.EffortOption{ID: level})
			}
		}
	}
	return details
}

// configuredID maps a configured alias or id to the model it stands for, or ""
// when it is unknown. Callers hold configMu.
func (s *conversation) configuredID(configured string) string {
	if configured == "" {
		return ""
	}
	if id := s.aliasOf[configured]; id != "" {
		return id
	}
	if base := strings.TrimSuffix(configured, "[1m]"); s.aliasOf[base] != "" {
		return s.aliasOf[base]
	} else if strings.HasPrefix(base, "claude-") {
		return base
	}
	return ""
}

// reportsEffort says whether the model takes effort, so it has a default level
// to show. What initialize declared wins; for a model it did not report (an
// older one) the official table of effort_table.go answers. A model that takes
// none, or that nobody knows, has no default level to claim.
func (s *conversation) reportsEffort(resolved, alias string) bool {
	s.configMu.Lock()
	for _, key := range []string{resolved, alias} {
		if taken, reported := s.takesEffort[key]; key != "" && reported {
			s.configMu.Unlock()
			return taken
		}
	}
	s.configMu.Unlock()
	spec, known := effortForAny(resolved, alias)
	return known && spec.supports
}

// reported says whether initialize declared anything about the model.
func (s *conversation) reported(resolved, alias string) bool {
	s.configMu.Lock()
	defer s.configMu.Unlock()
	for _, key := range []string{resolved, alias} {
		if _, ok := s.takesEffort[key]; key != "" && ok {
			return true
		}
	}
	return false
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

// LearnHistoryModel keeps the model of the last message of a resumed
// conversation, which Claude Code continues with, until init says otherwise.
func (s *conversation) LearnHistoryModel(model string) {
	s.configMu.Lock()
	// A model chosen for this chat wins over the one the saved conversation used.
	known := s.resolved != "" || s.model != ""
	s.configMu.Unlock()
	if !known {
		s.learnModel(model)
	}
}

// learnDefaultModel keeps what the "default" alias stands for, from the list
// the CLI reports when the chat starts.
func (s *conversation) learnDefaultModel(reported []wireModel) {
	for _, m := range reported {
		s.learnLevels(m)
		if modelValue.MatchString(m.Value) && modelValue.MatchString(m.Resolved) {
			s.configMu.Lock()
			if s.aliasOf == nil {
				s.aliasOf = map[string]string{}
			}
			s.aliasOf[m.Value] = m.Resolved
			s.configMu.Unlock()
		}
		if m.Value == "default" && modelValue.MatchString(m.Resolved) {
			s.configMu.Lock()
			s.defaultModel = m.Resolved
			s.configMu.Unlock()
		}
	}
}

// learnLevels keeps the effort levels a model declares, to drop an effort the
// next model does not take. A model that says nothing about effort stays unknown.
func (s *conversation) learnLevels(m wireModel) {
	m = declaredByTable(m)
	if m.SupportsEffort != nil && modelValue.MatchString(m.Value) {
		s.configMu.Lock()
		if s.takesEffort == nil {
			s.takesEffort = map[string]bool{}
		}
		s.takesEffort[m.Value] = *m.SupportsEffort
		if modelValue.MatchString(m.Resolved) {
			s.takesEffort[m.Resolved] = *m.SupportsEffort
		}
		s.configMu.Unlock()
	}
	if !modelValue.MatchString(m.Value) || (m.SupportsEffort == nil && len(m.EffortLevels) == 0) {
		return
	}
	levels := []string{}
	if m.SupportsEffort == nil || *m.SupportsEffort {
		levels = slices.Clone(m.EffortLevels)
	}
	s.configMu.Lock()
	if s.levels == nil {
		s.levels = map[string][]string{}
	}
	s.levels[m.Value] = levels
	s.configMu.Unlock()
}

// keepsEffort reports whether the chosen effort still applies to the model
// about to be used. Unknown models keep it: Claude decides anyway.
func (s *conversation) keepsEffort(model string) bool {
	s.configMu.Lock()
	defer s.configMu.Unlock()
	if s.effort == "" {
		return true
	}
	levels, known := s.levels[model]
	if !known {
		// Not reported by initialize: the official table, and unknown models keep it.
		spec, listed := effortFor(model)
		if !listed {
			return true
		}
		levels = spec.levels
	}
	return slices.Contains(levels, s.effort)
}

// Configure changes the model and/or the effort of the open conversation
// through the CLI's own control requests, so the history is kept. The change
// applies from the next turn on.
func (s *conversation) Configure(ctx context.Context, selection drivers.ModelSelection) error {
	resetModel, resetEffort := selection.Model == drivers.DefaultChoice, selection.Effort == drivers.DefaultChoice
	if selection.Model != "" && selection.Effort == "" && !s.keepsEffort(selection.Model) {
		// The new model does not declare the effort in use: go back to the default
		// in the same change, so the next request does not carry a level it refuses.
		selection.Effort, resetEffort = drivers.DefaultChoice, true
	}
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
