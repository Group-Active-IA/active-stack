package acp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func validWireID(id json.RawMessage) bool {
	if len(id) == 0 || len(id) > 256 {
		return false
	}
	var text string
	if id[0] == '"' {
		return json.Unmarshal(id, &text) == nil && text != ""
	}
	_, err := strconv.ParseInt(string(id), 10, 64)
	return err == nil
}

// permissionIDKey canonicalizes a validated number or string ID without
// conflating the JSON-RPC types.
func permissionIDKey(id json.RawMessage) string {
	if id[0] == '"' {
		var value string
		_ = json.Unmarshal(id, &value)
		return "string:" + value
	}
	value, _ := strconv.ParseInt(string(id), 10, 64)
	return "number:" + strconv.FormatInt(value, 10)
}

func (s *session) Send(ctx context.Context, message drivers.Message) error {
	s.actions.Lock()
	defer s.actions.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(message.Attachments) != 0 || len(message.Files) != 0 {
		return drivers.ErrUnsupported
	}
	text := strings.TrimSpace(message.Text)
	if text == "" || strings.HasPrefix(text, "/") || len(message.Text) > 32<<10 {
		return drivers.ErrInvalid
	}
	s.mu.Lock()
	if s.prompt != 0 {
		s.mu.Unlock()
		return drivers.ErrPending
	}
	s.sequence++
	s.prompt = s.sequence
	prompt := s.prompt
	s.interrupted = false
	s.mu.Unlock()

	if !s.emit(drivers.Event{Type: "user.message", Text: message.Text}) || !s.emit(drivers.Event{Type: "turn.started"}) {
		return drivers.ErrClosed
	}
	return s.write(map[string]any{"id": prompt, "method": "session/prompt", "params": map[string]any{
		"sessionId": s.id, "prompt": []map[string]string{{"type": "text", "text": message.Text}},
	}})
}

func (s *session) Interrupt(ctx context.Context) error {
	s.actions.Lock()
	defer s.actions.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	if s.prompt == 0 {
		s.mu.Unlock()
		return nil
	}
	s.interrupted = true
	s.permission = nil
	s.mu.Unlock()
	return s.write(map[string]any{"method": "session/cancel", "params": map[string]string{"sessionId": s.id}})
}

func (s *session) update(params json.RawMessage, response *strings.Builder) bool {
	var update struct {
		SessionID string `json:"sessionId"`
		Update    struct {
			Type    string `json:"sessionUpdate"`
			Content struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			Options []configOption `json:"configOptions"`
			Meta    struct {
				Child json.RawMessage `json:"opencode/child-session"`
			} `json:"_meta"`
		} `json:"update"`
	}
	if json.Unmarshal(params, &update) != nil || update.SessionID != s.id {
		return true
	}
	if update.Update.Type == "config_option_update" {
		if s.modelForVerification != "" {
			for _, option := range update.Update.Options {
				if option.Category == "model" {
					return option.Current == s.modelForVerification
				}
			}
			return false
		}
		return s.setModel(update.Update.Options)
	}
	s.mu.Lock()
	active := s.prompt != 0 && !s.interrupted
	s.mu.Unlock()
	if !active || len(update.Update.Meta.Child) != 0 || update.Update.Type != "agent_message_chunk" || update.Update.Content.Type != "text" {
		return true
	}
	if response.Len()+len(update.Update.Content.Text) > 1<<20 {
		return false
	}
	response.WriteString(update.Update.Content.Text)
	return true
}

func (s *session) finish(message wireMessage, response *strings.Builder) {
	var id uint64
	if json.Unmarshal(message.ID, &id) != nil {
		return
	}
	s.mu.Lock()
	if id != s.prompt || s.prompt == 0 {
		s.mu.Unlock()
		return
	}
	cancelled := s.interrupted
	defer func() {
		s.prompt, s.permission = 0, nil
		s.mu.Unlock()
	}()

	text := response.String()
	response.Reset()
	var result struct {
		StopReason string `json:"stopReason"`
	}
	if cancelled {
		s.emit(drivers.Event{Type: "turn.cancelled"})
		return
	}
	if len(message.Error) > 0 || json.Unmarshal(message.Result, &result) != nil || result.StopReason == "" {
		s.emit(drivers.Event{Type: "turn.failed", Reason: "terminal_required"})
		return
	}
	if result.StopReason == "cancelled" {
		s.emit(drivers.Event{Type: "turn.cancelled"})
		return
	}
	if text != "" {
		s.emit(drivers.Event{Type: "assistant.completed", Text: text})
	}
	s.emit(drivers.Event{Type: "turn.completed"})
}

type permission struct {
	wireID   json.RawMessage
	id       string
	allow    string
	reject   string
	approval drivers.Approval
}

func (s *session) requestPermission(message wireMessage) bool {
	var request struct {
		SessionID string `json:"sessionId"`
		Tool      struct {
			Kind    string `json:"kind"`
			ID      string `json:"toolCallId"`
			Content []struct {
				Type string          `json:"type"`
				Path string          `json:"path"`
				Old  json.RawMessage `json:"oldText"`
				New  *string         `json:"newText"`
			} `json:"content"`
		} `json:"toolCall"`
		Options []struct {
			Kind string `json:"kind"`
			ID   string `json:"optionId"`
		} `json:"options"`
	}
	p := &permission{wireID: message.ID}
	if json.Unmarshal(message.Params, &request) != nil || request.SessionID != s.id {
		return s.reply(p, "") == nil
	}
	seen := make(map[string]bool)
	for _, option := range request.Options {
		if option.ID == "" || len(option.ID) > 256 || seen[option.ID] {
			return s.reply(p, "") == nil
		}
		seen[option.ID] = true
		switch option.Kind {
		case "allow_once":
			if p.allow != "" {
				return s.reply(p, "") == nil
			}
			p.allow = option.ID
		case "reject_once":
			if p.reject != "" {
				return s.reply(p, "") == nil
			}
			p.reject = option.ID
		}
	}
	if request.Tool.Kind != "edit" || request.Tool.ID == "" || len(request.Tool.Content) != 1 || len(p.allow) == 0 || len(p.reject) == 0 || p.allow == p.reject {
		return s.reply(p, p.reject) == nil
	}
	diff := request.Tool.Content[0]
	before := ""
	operation := drivers.CreateFile
	if len(diff.Old) == 0 {
		return s.reply(p, p.reject) == nil
	}
	if !bytes.Equal(diff.Old, []byte("null")) {
		if json.Unmarshal(diff.Old, &before) != nil {
			return s.reply(p, p.reject) == nil
		}
		operation = drivers.EditFile
	}
	if diff.Type != "diff" || diff.New == nil || before == *diff.New || len(before)+len(*diff.New) > 32<<10 || !filepath.IsAbs(diff.Path) {
		return s.reply(p, p.reject) == nil
	}
	local, err := filepath.Rel(s.dir, diff.Path)
	if err != nil || !filepath.IsLocal(local) || local == "." {
		return s.reply(p, p.reject) == nil
	}
	p.approval = drivers.Approval{Operation: operation, Tool: "edit", Path: filepath.ToSlash(local), Before: before, After: *diff.New}
	if !s.verifyDiff(p.approval) {
		return s.reply(p, p.reject) == nil
	}
	s.mu.Lock()
	if s.prompt == 0 || s.interrupted || s.permission != nil {
		s.mu.Unlock()
		return s.reply(p, p.reject) == nil
	}
	s.sequence++
	p.id = "acp-" + strconv.FormatUint(s.sequence, 10)
	p.approval.ID = p.id
	s.permission = p
	s.mu.Unlock()
	return s.emit(drivers.Event{Type: "approval.requested", Approval: &p.approval})
}

func (s *session) reply(p *permission, choice string) error {
	outcome := map[string]string{"outcome": "cancelled"}
	if choice != "" {
		outcome = map[string]string{"outcome": "selected", "optionId": choice}
	}
	return s.write(map[string]any{"id": p.wireID, "result": map[string]any{"outcome": outcome}})
}

func (s *session) Decide(ctx context.Context, id string, decision drivers.Decision) error {
	s.actions.Lock()
	defer s.actions.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if decision != drivers.Allow && decision != drivers.Deny {
		return drivers.ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.permission
	if p == nil || p.id != id {
		return drivers.ErrRequestGone
	}
	s.permission = nil
	selection := p.reject
	requestedAllow := decision == drivers.Allow
	if requestedAllow {
		if s.verifyDiff(p.approval) {
			selection = p.allow
		} else {
			decision = drivers.Deny
		}
	}
	if err := s.reply(p, selection); err != nil {
		return err
	}
	s.emit(drivers.Event{Type: "approval.resolved", RequestID: id, Decision: decision})
	if requestedAllow && decision == drivers.Deny {
		return drivers.ErrRequestGone
	}
	return nil
}

// ACP represents the complete old file, unlike the generic approval contract
// which also accepts a unique edit fragment. Verify the complete ACP snapshot.
func (s *session) verifyDiff(a drivers.Approval) bool {
	const limit = 32 << 10
	if !fs.ValidPath(a.Path) || a.Path == "." || strings.ContainsAny(a.Path, "\\\x00:") ||
		!utf8.ValidString(a.Path+a.Before+a.After) ||
		len(a.Before)+len(a.After) > limit || strings.ContainsRune(a.Before+a.After, 0) {
		return false
	}
	for _, segment := range strings.Split(strings.ToLower(a.Path), "/") {
		switch segment {
		case ".git", ".ssh", ".gnupg", ".claude", ".codex", ".opencode", ".env", ".netrc", ".npmrc", ".pypirc":
			return false
		}
		if strings.HasPrefix(segment, ".env.") {
			return false
		}
	}
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return false
	}
	defer root.Close()
	local := filepath.FromSlash(a.Path)
	for dir := filepath.Dir(local); dir != "."; dir = filepath.Dir(dir) {
		info, err := root.Lstat(dir)
		if err != nil || !info.IsDir() {
			return false
		}
	}
	info, err := root.Lstat(local)
	if a.Operation == drivers.CreateFile {
		return errors.Is(err, fs.ErrNotExist)
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(a.Before)) {
		return false
	}
	f, err := root.Open(local)
	if err != nil {
		return false
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return false
	}
	old, err := io.ReadAll(io.LimitReader(f, limit+1))
	return err == nil && string(old) == a.Before
}
