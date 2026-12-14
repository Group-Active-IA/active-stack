package claude

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type wireEvent struct {
	// SlashCommands and Skills come on the init message.
	SessionID     string   `json:"session_id"`
	SlashCommands []string `json:"slash_commands"`
	// Model is the model the CLI uses, on the init message.
	Model string `json:"model"`
	// Status and CompactResult describe a compaction (system/status).
	Status        string `json:"status"`
	CompactResult string `json:"compact_result"`
	CompactError  string `json:"compact_error"`
	// LocalCommandRun and LocalCommandOutcome describe a slash command the CLI
	// ran itself (such as /compact with nothing to compact).
	LocalCommandRun struct {
		Command string `json:"command"`
	} `json:"local_command_run"`
	LocalCommandOutcome struct {
		Kind string `json:"kind"`
	} `json:"local_command_outcome"`
	Skills  []string `json:"skills"`
	Type    string   `json:"type"`
	Subtype string   `json:"subtype"`
	IsError bool     `json:"is_error"`
	// The result of a turn that failed, and the synthetic assistant message that
	// precedes it, say why: an API status, an error code and the CLI's own text.
	Result         string `json:"result"`
	APIErrorStatus int    `json:"api_error_status"`
	APIError       string `json:"api_error"`
	TerminalReason string `json:"terminal_reason"`
	// IsAPIErrorMessage marks the assistant message the CLI writes itself to
	// report an API failure; it repeats the text of the result.
	IsAPIErrorMessage bool `json:"is_api_error_message"`
	APIErrorParams    struct {
		RateLimitInfo wireRateLimit `json:"rate_limit_info"`
	} `json:"api_error_params"`
	// RateLimitInfo comes with rate_limit_event, before the failure it explains.
	RateLimitInfo wireRateLimit `json:"rate_limit_info"`
	// api_retry: the CLI retries a failed request by itself.
	Attempt     int `json:"attempt"`
	MaxRetries  int `json:"max_retries"`
	RetryDelay  int `json:"retry_delay_ms"`
	ErrorStatus int `json:"error_status"`
	// ToolUseResult carries the outcome of a tool call on "user" messages; its shape depends on the tool.
	ToolUseResult json.RawMessage `json:"tool_use_result"`
	// Tasks comes with background_tasks_changed: what runs in the background now.
	Tasks []struct {
		ID          string `json:"task_id"`
		Type        string `json:"task_type"`
		Description string `json:"description"`
	} `json:"tasks"`
	RequestID string `json:"request_id"`
	Request   struct {
		Subtype string          `json:"subtype"`
		Tool    string          `json:"tool_name"`
		Input   json.RawMessage `json:"input"`
		// ToolUseID names the tool call the request is about, when the CLI says it.
		ToolUseID string `json:"tool_use_id"`
	} `json:"request"`
	Response struct {
		Subtype   string `json:"subtype"`
		RequestID string `json:"request_id"`
		// Body answers the "initialize" request with the commands and skills the CLI knows.
		Body struct {
			Commands []struct {
				Name         string `json:"name"`
				Description  string `json:"description"`
				ArgumentHint string `json:"argumentHint"`
			} `json:"commands"`
			Models []wireModel `json:"models"`
			// Model answers set_model with the model now in use.
			Model string `json:"model"`
		} `json:"response"`
	} `json:"response"`
	Message struct {
		ID      string       `json:"id"`
		Content contentParts `json:"content"`
		// Usage is what the request held, so the last one measures the context in use.
		Usage *struct {
			Input      int64 `json:"input_tokens"`
			Output     int64 `json:"output_tokens"`
			CacheRead  int64 `json:"cache_read_input_tokens"`
			CacheWrite int64 `json:"cache_creation_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
	// ModelUsage carries the context window of each model used in the turn.
	ModelUsage map[string]struct {
		ContextWindow int64 `json:"contextWindow"`
	} `json:"modelUsage"`
	// ParentToolUseID is set when a subagent produced the message.
	ParentToolUseID string `json:"parent_tool_use_id"`
	// StreamEvent is the raw API event of a "stream_event" line.
	StreamEvent json.RawMessage `json:"event"`
	CostUSD     *float64        `json:"total_cost_usd"`
	Usage       *struct {
		Input      *int64 `json:"input_tokens"`
		Output     *int64 `json:"output_tokens"`
		CacheRead  *int64 `json:"cache_read_input_tokens"`
		CacheWrite *int64 `json:"cache_creation_input_tokens"`
	} `json:"usage"`
}

type wireRateLimit struct {
	Status   string `json:"status"`
	ResetsAt int64  `json:"resetsAt"`
}

type contentPart struct {
	Type     string          `json:"type"`
	Text     string          `json:"text"`
	Thinking string          `json:"thinking"`
	Name     string          `json:"name"`
	ID       string          `json:"id"`
	Input    json.RawMessage `json:"input"`
	// ToolUseID, Content and IsError describe a tool_result part.
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
}

const (
	maxToolDetail   = 2 << 10
	maxToolOutput   = 8 << 10
	maxThinking     = 8 << 10
	maxDeltaText    = 64 << 10
	deltaFlushEvery = 50 * time.Millisecond
)

// cut keeps at most max bytes of text, on a character boundary, and says whether it cut.
func cut(text string, max int) (string, bool) {
	if len(text) <= max {
		return strings.ToValidUTF8(text, ""), false
	}
	return strings.ToValidUTF8(text[:max], ""), true
}

// toolDetail returns what a call acts on besides a file: a command, a search
// pattern, an address or a query, cut to a short length.
func toolDetail(input json.RawMessage) string {
	var fields struct {
		Command string `json:"command"`
		Pattern string `json:"pattern"`
		URL     string `json:"url"`
		Query   string `json:"query"`
	}
	if json.Unmarshal(input, &fields) != nil {
		return ""
	}
	for _, value := range []string{fields.Command, fields.Pattern, fields.URL, fields.Query} {
		if value != "" {
			text, cutShort := cut(value, maxToolDetail)
			if cutShort {
				text += "…"
			}
			return text
		}
	}
	return ""
}

// resultText reads a tool_result content: a plain string or a list of text parts.
func resultText(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &parts) != nil {
		return ""
	}
	var out strings.Builder
	for _, part := range parts {
		if part.Type == "text" && out.Len() < maxToolOutput*2 {
			out.WriteString(part.Text)
		}
	}
	return out.String()
}

// shortID keeps a tool call id only when it is a plausible, short one.
func shortID(id string) string {
	if len(id) > 128 {
		return ""
	}
	return id
}

// toolTarget returns the file a tool call refers to, cut to a short length.
// Nothing else from the input is kept.
func toolTarget(input json.RawMessage) string {
	var fields struct {
		Path  string `json:"file_path"`
		Skill string `json:"skill"`
	}
	if json.Unmarshal(input, &fields) != nil || len(fields.Path) > 512 || len(fields.Skill) > 128 {
		return ""
	}
	if fields.Path == "" {
		return fields.Skill
	}
	return fields.Path
}

// contentParts accepts what the CLI sends as "content": a list of parts, or a
// plain string. The string form carries the CLI's own notices (for example
// "Set model to …" echoed after a live change) and holds nothing to show, so it
// is read as empty instead of being mistaken for a broken protocol.
type contentParts []contentPart

func (c *contentParts) UnmarshalJSON(data []byte) error {
	var parts []contentPart
	if json.Unmarshal(data, &parts) != nil {
		parts = nil
	}
	*c = parts
	return nil
}

type protocolState struct {
	// lastContext is the size of the latest request of the main agent, in tokens.
	lastContext int64
	// resetsAt is when the plan limit ends, as the CLI said just before failing.
	resetsAt int64
	// pending is the request the person sees now; waiting holds the ones that
	// arrived meanwhile, in order. Each one is answered by its own id.
	pending *approval
	waiting []*approval
	seen    map[string]bool
	turn    bool
	// interruptAt is set while an interruption waits for the CLI to end the turn.
	interruptAt time.Time
	interrupts  int
	// compactDoneAt is when a compaction finished inside an open turn. Claude
	// Code 2.1.319 closes that turn with a result a few milliseconds later; if
	// it never comes, the turn is closed here so the chat is not left busy.
	compactDoneAt time.Time
	// compactAsked: the open turn was started by a /compact message.
	compactAsked bool
	// tasks is the agent's task list, built from TaskCreate and TaskUpdate results.
	tasks []drivers.Todo
	// Streaming: the message being streamed, the text of each text block so far
	// (by stream index) and the ordinal of that block among the message's text
	// blocks, which the completed text uses too. flushed is when a snapshot last left.
	streamMsg    string
	streamText   map[int]string
	streamOrd    map[int]int
	dirty        map[int]bool
	flushed      time.Time
	completedMsg string
	completedN   int
}

func blockID(message string, ordinal int) string {
	if message == "" {
		message = "stream"
	}
	return message + "#" + strconv.Itoa(ordinal)
}

// stream reads the partial-message events: only text deltas are used, as
// snapshots of the block so far. Anything else is ignored, never rejected.
func (p *protocolState) stream(s *conversation, e wireEvent) bool {
	if e.ParentToolUseID != "" {
		return true
	}
	var payload struct {
		Type    string `json:"type"`
		Index   int    `json:"index"`
		Message struct {
			ID string `json:"id"`
		} `json:"message"`
		Delta struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"delta"`
	}
	if json.Unmarshal(e.StreamEvent, &payload) != nil {
		return true
	}
	// A turn the agent begins by itself starts here, with the message id.
	if payload.Type == "message_start" && !p.openTurn(s) {
		return false
	}
	if !p.turn {
		return true
	}
	switch payload.Type {
	case "message_start":
		if !p.flushDeltas(s) {
			return false
		}
		p.streamMsg = payload.Message.ID
		p.streamText, p.streamOrd, p.dirty = map[int]string{}, map[int]int{}, map[int]bool{}
	case "content_block_delta":
		if payload.Delta.Type != "text_delta" || payload.Delta.Text == "" || payload.Index < 0 || payload.Index > 64 {
			return true
		}
		if p.streamText == nil {
			p.streamText, p.streamOrd, p.dirty = map[int]string{}, map[int]int{}, map[int]bool{}
		}
		if _, known := p.streamOrd[payload.Index]; !known {
			p.streamOrd[payload.Index] = len(p.streamOrd)
		}
		if len(p.streamText[payload.Index]) < maxDeltaText {
			p.streamText[payload.Index] += payload.Delta.Text
		}
		p.dirty[payload.Index] = true
		if time.Since(p.flushed) >= deltaFlushEvery {
			return p.flushDeltas(s)
		}
	}
	return true
}

// flushDeltas sends the snapshot of every text block that changed since the last
// one. Snapshots may be dropped under pressure; the completed text replaces them.
func (p *protocolState) flushDeltas(s *conversation) bool {
	for index := range p.dirty {
		delete(p.dirty, index)
		text, _ := cut(p.streamText[index], maxDeltaText)
		if !s.emitDelta(drivers.Event{Type: "assistant.delta", ID: blockID(p.streamMsg, p.streamOrd[index]), Text: text}) {
			return false
		}
	}
	p.flushed = time.Now()
	return true
}

type approval struct {
	id      string
	tool    string
	kind    string
	input   json.RawMessage
	expires time.Time
	// questions is set when the agent asked the person something.
	questions []drivers.Question
}

// interruptGrace is how long the CLI has to end an interrupted turn before the
// process is stopped instead.
const interruptGrace = 10 * time.Second

// compactGrace is how long the CLI has, after a compaction finished, to send
// the result that ends the turn.
const compactGrace = 5 * time.Second

func controlResponse(id string, decision drivers.Decision, input json.RawMessage, rules []any) any {
	response := map[string]any{"behavior": "deny"}
	if decision.Allows() {
		response["behavior"] = "allow"
		response["updatedInput"] = input
		if len(rules) > 0 {
			response["updatedPermissions"] = rules
		}
	} else {
		response["message"] = "The user did not authorize this change."
	}
	return map[string]any{"type": "control_response", "response": map[string]any{
		"subtype": "success", "request_id": id, "response": response,
	}}
}

// rememberedRule is the permission rule stored for a call the person allowed
// "for the session" or "always". Fixed deny rules stay in force: the CLI gives
// deny rules precedence over allow rules.
func rememberedRule(a *approval, d drivers.Decision) []any {
	if !d.Remembers() {
		return nil
	}
	rule := map[string]any{"toolName": a.tool}
	switch a.tool {
	case "WebSearch":
	case "Skill":
		var in struct {
			Skill string `json:"skill"`
		}
		if json.Unmarshal(a.input, &in) != nil || in.Skill == "" {
			return nil
		}
		rule["ruleContent"] = in.Skill
	case "WebFetch":
		var in struct {
			URL string `json:"url"`
		}
		u, err := url.Parse("")
		if json.Unmarshal(a.input, &in) == nil {
			u, err = url.Parse(in.URL)
		}
		if err != nil || u.Hostname() == "" {
			return nil
		}
		rule["ruleContent"] = "domain:" + u.Hostname()
	case "NotebookEdit":
		// It writes files without the diff review: always asked, never remembered.
		return nil
	case "EnterPlanMode", "ExitPlanMode":
		// They change the permission mode: decided every time.
		return nil
	}
	if a.tool == "Bash" {
		var in struct {
			Command string `json:"command"`
		}
		if json.Unmarshal(a.input, &in) != nil || strings.TrimSpace(in.Command) == "" || strings.ContainsAny(in.Command, "\n\r") {
			return nil
		}
		rule["ruleContent"] = bashRule(strings.TrimSpace(in.Command))
	}
	destination := "session"
	if d == drivers.AllowAlways {
		// The CLI writes it to .claude/settings.local.json of the project.
		destination = "localSettings"
	}
	return []any{map[string]any{"type": "addRules", "behavior": "allow", "destination": destination, "rules": []any{rule}}}
}

func (p *protocolState) find(id string) *approval {
	if p.pending != nil && p.pending.id == id {
		return p.pending
	}
	for _, a := range p.waiting {
		if a.id == id {
			return a
		}
	}
	return nil
}

// remove takes a request out of the line; the next waiting one becomes the current.
func (p *protocolState) remove(target *approval) {
	if p.pending == target {
		p.pending = nil
		if len(p.waiting) > 0 {
			p.pending, p.waiting = p.waiting[0], p.waiting[1:]
		}
		return
	}
	p.waiting = slices.DeleteFunc(p.waiting, func(a *approval) bool { return a == target })
}

func (p *protocolState) resolve(s *conversation, target *approval, d drivers.Decision) error {
	return p.resolveWith(s, target, d, nil)
}

// resolveWith answers one request. For a question, answers are the person's
// replies keyed by question text, merged into the original input.
func (p *protocolState) resolveWith(s *conversation, a *approval, d drivers.Decision, answers map[string]string) error {
	if d.Remembers() && (a.kind != drivers.KindTool || rememberedRule(a, d) == nil || (d == drivers.AllowAlways && !s.hooks)) {
		return drivers.ErrInvalid
	}
	input := a.input
	if d.Allows() && a.questions != nil {
		merged, err := json.Marshal(map[string]any{"questions": a.questions, "answers": answers})
		if err != nil {
			return drivers.ErrInvalid
		}
		input = merged
	}
	p.remove(a)
	rules, mode := rememberedRule(a, d), ""
	if d.Allows() && (a.tool == "EnterPlanMode" || a.tool == "ExitPlanMode") {
		// The CLI moves itself out of (or into) plan mode with this update, and the
		// session is told so the permission selector shows the new mode.
		mode = s.planModeChange(a.tool)
		rules = setModeRule(mode)
	}
	if err := s.enqueue(controlResponse(a.id, d, input, rules)); err != nil {
		return err
	}
	s.emit(drivers.Event{Type: "approval.resolved", RequestID: a.id, Decision: d})
	if mode != "" {
		s.emit(drivers.Event{Type: "permission.mode", Text: mode})
	}
	return nil
}

func (p *protocolState) expire(s *conversation) {
	now := time.Now()
	for _, a := range slices.Clone(append([]*approval{p.pending}, p.waiting...)) {
		if a != nil && !now.Before(a.expires) {
			_ = p.resolve(s, a, drivers.Deny)
		}
	}
	if p.turn && !p.interruptAt.IsZero() && now.After(p.interruptAt) {
		// The CLI did not end the interrupted turn: stop the process.
		s.cancel()
	}
	if p.turn && !p.compactDoneAt.IsZero() && now.After(p.compactDoneAt.Add(compactGrace)) {
		// Compaction finished and no result followed: close the turn.
		p.compactDoneAt, p.interruptAt, p.compactAsked = time.Time{}, time.Time{}, false
		p.turn = false
		s.emit(drivers.Event{Type: "turn.completed"})
	}
}

// openTurn starts a turn the agent began by itself, if none is open.
func (p *protocolState) openTurn(s *conversation) bool {
	if p.turn {
		return true
	}
	p.turn = true
	return s.emit(drivers.Event{Type: "turn.started"})
}

// denyAll refuses every request still waiting for the person.
func (p *protocolState) denyAll(s *conversation) {
	for _, a := range slices.Clone(append([]*approval{p.pending}, p.waiting...)) {
		if a != nil {
			_ = p.resolve(s, a, drivers.Deny)
		}
	}
}

// interrupt asks the CLI to stop the current turn and keeps the session. Every
// request still waiting for the person is denied, because the turn that asked
// for it is over.
func (p *protocolState) interrupt(s *conversation) error {
	if !p.turn {
		return nil
	}
	p.denyAll(s)
	p.interrupts++
	id := "interrupt-" + strconv.Itoa(p.interrupts)
	if err := s.enqueue(map[string]any{"type": "control_request", "request_id": id, "request": map[string]any{"subtype": "interrupt"}}); err != nil {
		return err
	}
	p.interruptAt = time.Now().Add(interruptGrace)
	return nil
}

func (p *protocolState) handle(s *conversation, a action) error {
	if a.interrupt {
		return p.interrupt(s)
	}
	if a.decision != "" {
		if !s.edit {
			return drivers.ErrUnsupported
		}
		p.expire(s)
		target := p.find(a.requestID)
		if target == nil {
			return drivers.ErrRequestGone
		}
		if a.answers != nil {
			if target.questions == nil || !validAnswers(target.questions, a.answers) {
				return drivers.ErrInvalid
			}
			return p.resolveWith(s, target, drivers.Allow, a.answers)
		}
		if target.questions != nil && a.decision.Allows() {
			return drivers.ErrInvalid // a question is answered, not approved
		}
		return p.resolve(s, target, a.decision)
	}
	if p.turn {
		return drivers.ErrPending
	}
	msg := map[string]any{
		"type": "user", "message": map[string]any{"role": "user", "content": userContent(a.text, a.files, a.local)},
		"parent_tool_use_id": nil, "session_id": "default",
	}
	if err := s.enqueue(msg); err != nil {
		return err
	}
	p.turn = true
	// Only a compaction the person asked for ends its turn early: the CLI also
	// compacts by itself in the middle of a long turn that goes on afterwards.
	fields := strings.Fields(a.text)
	p.compactAsked = len(fields) > 0 && fields[0] == "/compact"
	s.emit(drivers.Event{Type: "user.message", Text: shownText(a.text, a.files, a.local)})
	s.emit(drivers.Event{Type: "turn.started"})
	return nil
}

func (p *protocolState) decode(s *conversation, e wireEvent) bool {
	if e.Type != "stream_event" && !p.flushDeltas(s) {
		return false
	}
	switch e.Type {
	case "stream_event":
		return p.stream(s, e)
	case "system":
		if e.Subtype == "init" {
			s.learnModel(e.Model)
			return s.emit(drivers.Event{Type: "session.commands", Catalog: s.learnCatalog(e), AgentSessionID: validSessionID(e.SessionID)})
		}
		if e.Subtype == "status" {
			if e.Status == "compacting" {
				return s.emit(drivers.Event{Type: "compact.started"})
			}
			if e.CompactResult != "" {
				if p.turn && p.compactAsked {
					p.compactDoneAt = time.Now()
				}
				text, _ := cut(strings.Join(strings.Fields(e.CompactError), " "), maxFailureText)
				return s.emit(drivers.Event{Type: "compact.finished", Reason: e.CompactResult, Text: text})
			}
			return true
		}
		if e.Subtype == "background_tasks_changed" {
			return s.emit(drivers.Event{Type: "background.updated", Jobs: parseJobs(e)})
		}
		if e.Subtype == "api_retry" && p.turn && e.Attempt > 0 && e.MaxRetries > 0 {
			return s.emit(drivers.Event{Type: "turn.retrying", Retry: &drivers.Retry{
				Attempt: e.Attempt, Max: e.MaxRetries, DelayMs: max(e.RetryDelay, 0), Status: e.ErrorStatus}})
		}
	case "rate_limit_event":
		p.learnReset(e.RateLimitInfo)
	case "user":
		for _, part := range e.Message.Content {
			if part.Type != "tool_result" || part.ToolUseID == "" || len(part.ToolUseID) > 128 {
				continue
			}
			output, truncated := cut(resultText(part.Content), maxToolOutput)
			if !s.emit(drivers.Event{Type: "tool.result", ID: part.ToolUseID, Output: output, Truncated: truncated,
				Failed: part.IsError, Parent: shortID(e.ParentToolUseID), Images: s.keepImages(part.Content)}) {
				return false
			}
		}
		if p.applyTaskResult(e.ToolUseResult) {
			return s.emit(drivers.Event{Type: "todo.updated", Todos: slices.Clone(p.tasks)})
		}
	case "warning":
		// A line the reader could not use. The session keeps running.
		return s.emit(drivers.Event{Type: "protocol.warning", Text: e.Subtype})
	case "assistant":
		if e.LocalCommandRun.Command == "compact" && e.LocalCommandOutcome.Kind == "failed" {
			// Nothing to compact: the CLI answers with an error message of its own and
			// no status. It is reported as a failed compaction, not as something the
			// agent said; the result that follows ends the turn.
			var text string
			for _, part := range e.Message.Content {
				if part.Type == "text" {
					text, _ = cut(strings.Join(strings.Fields(part.Text), " "), maxFailureText)
					break
				}
			}
			return s.emit(drivers.Event{Type: "compact.finished", Reason: "failed", Text: text})
		}
		if e.IsAPIErrorMessage {
			// The CLI's own report of an API failure. The result that follows says it
			// again with its reason, so it is not shown as something the agent said.
			p.learnReset(e.APIErrorParams.RateLimitInfo)
			if e.APIError == "media_removed" {
				// Not a failure: the CLI retried without the document the API could not
				// process, and the turn goes on. The person has to know it was not read.
				var text string
				for _, part := range e.Message.Content {
					if part.Type == "text" {
						text, _ = cut(strings.Join(strings.Fields(part.Text), " "), maxFailureText)
						break
					}
				}
				return s.emit(drivers.Event{Type: "turn.notice", Reason: drivers.NoticeMediaRemoved, Text: text})
			}
			return true
		}
		// The agent can speak after the result, when a background task finishes:
		// that is a turn of its own and ends with its own result.
		if e.ParentToolUseID == "" && !p.openTurn(s) {
			return false
		}
		if u := e.Message.Usage; u != nil && e.ParentToolUseID == "" {
			p.lastContext = u.Input + u.CacheRead + u.CacheWrite + u.Output
		}
		for _, part := range e.Message.Content {
			switch part.Type {
			case "tool_use":
				if !s.emit(drivers.Event{Type: "tool.used", Text: part.Name, Reason: toolTarget(part.Input),
					ID: shortID(part.ID), Detail: toolDetail(part.Input), Parent: shortID(e.ParentToolUseID)}) {
					return false
				}
				if part.Name == "TodoWrite" {
					if todos := parseTodos(part.Input); todos != nil && !s.emit(drivers.Event{Type: "todo.updated", Todos: todos}) {
						return false
					}
				}
			case "thinking", "redacted_thinking":
				thought, _ := cut(part.Thinking, maxThinking)
				if !s.emit(drivers.Event{Type: "thinking", Text: thought, Parent: shortID(e.ParentToolUseID)}) {
					return false
				}
			}
			if part.Type == "text" && part.Text != "" {
				text := part.Text
				if len(text) > maxReply {
					text = strings.ToValidUTF8(text[:maxReply], "") + "…"
				}
				if e.Message.ID != p.completedMsg {
					p.completedMsg, p.completedN = e.Message.ID, 0
				}
				id := ""
				if e.ParentToolUseID == "" {
					id = blockID(e.Message.ID, p.completedN)
					p.completedN++
				}
				if !s.emit(drivers.Event{Type: "assistant.completed", Text: text, ID: id, Parent: shortID(e.ParentToolUseID)}) {
					return false
				}
			}
		}
	case "control_request":
		return p.permission(s, e)
	case "control_response":
		if e.Response.RequestID == catalogRequestID {
			if e.Response.Subtype != "success" {
				return true
			}
			names := make([]string, 0, len(e.Response.Body.Commands))
			for _, command := range e.Response.Body.Commands {
				names = append(names, command.Name)
			}
			catalog := s.learnNames(names, nil)
			for _, command := range e.Response.Body.Commands {
				if !commandName.MatchString(command.Name) {
					continue
				}
				if text := cleanDescription(command.Description); text != "" {
					if catalog.Descriptions == nil {
						catalog.Descriptions = map[string]string{}
					}
					catalog.Descriptions[command.Name] = text
				}
				if text := cleanDescription(command.ArgumentHint); text != "" {
					if catalog.Hints == nil {
						catalog.Hints = map[string]string{}
					}
					catalog.Hints[command.Name] = text
				}
			}
			catalog.Models = modelOptions(e.Response.Body.Models)
			s.learnDefaultModel(e.Response.Body.Models)
			return s.emit(drivers.Event{Type: "session.commands", Catalog: catalog})
		}
		s.answered(e)
	case "result":
		// A request can still be waiting, from a background task: its turn is over,
		// so it is refused and the chat goes on.
		p.denyAll(s)
		inTurn := p.turn
		interrupted := !p.interruptAt.IsZero()
		p.turn, p.interruptAt, p.compactDoneAt, p.compactAsked = false, time.Time{}, time.Time{}, false
		if e.Usage != nil {
			s.emit(drivers.Event{Type: "usage.reported", Usage: &drivers.Usage{
				InputTokens: e.Usage.Input, OutputTokens: e.Usage.Output,
				CachedInputTokens: e.Usage.CacheRead, CacheWriteInputTokens: e.Usage.CacheWrite,
				ContextWindow: p.contextWindow(e), ContextUsed: p.contextUsed(),
			}})
		}
		if e.CostUSD != nil && *e.CostUSD >= 0 {
			s.emit(drivers.Event{Type: "cost.reported", CostUSD: e.CostUSD})
		}
		if !inTurn {
			return true
		}
		if interrupted {
			return s.emit(drivers.Event{Type: "turn.cancelled"})
		}
		if e.IsError || e.Subtype != "success" {
			failure := failureOf(e, p.resetsAt)
			p.resetsAt = 0
			return s.emit(failure)
		}
		p.resetsAt = 0
		return s.emit(drivers.Event{Type: "turn.completed"})
	}
	return true
}

// learnReset keeps the time a rejected request says the plan limit ends.
func (p *protocolState) learnReset(info wireRateLimit) {
	if info.Status == "rejected" && info.ResetsAt > 0 {
		p.resetsAt = info.ResetsAt
	}
}

const maxFailureText = 1 << 10

// failureOf turns a failed result into a turn.failed event with a reason code
// and the CLI's readable text. The codes come from what Claude Code 2.1.319
// reports: terminal_reason prompt_too_long, api_error pdf_too_large and
// usage_limit_reached, and the HTTP status for throttling (429) and overload (529).
func failureOf(e wireEvent, resetsAt int64) drivers.Event {
	reason := drivers.FailOther
	switch {
	case e.TerminalReason == "prompt_too_long":
		reason = drivers.FailContextExceeded
	case e.APIError == "pdf_too_large":
		reason = drivers.FailPDFRejected
	case e.APIErrorStatus == 429 && e.APIError == "usage_limit_reached":
		reason = drivers.FailUsageLimit
	case e.APIErrorStatus == 429:
		reason = drivers.FailRateLimited
	case e.APIErrorStatus == 529:
		reason = drivers.FailOverloaded
	}
	text, _ := cut(strings.Join(strings.Fields(e.Result), " "), maxFailureText)
	event := drivers.Event{Type: "turn.failed", Reason: reason, Text: text}
	if reason == drivers.FailUsageLimit {
		event.ResetsAt = resetsAt
	}
	return event
}

func (p *protocolState) permission(s *conversation, e wireEvent) bool {
	if !s.edit || e.RequestID == "" || len(e.RequestID) > 128 {
		return false
	}
	// A background task can ask after the turn ended.
	if e.Request.Subtype == "can_use_tool" && !p.openTurn(s) {
		return false
	}
	// Answered before the prompt limit: an automatic mode can edit many times.
	if s.automaticChange(e) {
		return s.enqueue(controlResponse(e.RequestID, drivers.Allow, e.Request.Input, nil)) == nil
	}
	if len(p.seen) >= 256 {
		return false
	}
	if p.seen[e.RequestID] {
		return true
	}
	p.seen[e.RequestID] = true
	if s.planFileWrite(e) {
		return s.enqueue(controlResponse(e.RequestID, drivers.Allow, e.Request.Input, nil)) == nil
	}
	request, ok := reviewableApproval(s.directory, s.withPlan(e))
	if !ok {
		return s.denyUnreviewable(e)
	}
	if len(p.waiting) >= maxWaiting || !p.interruptAt.IsZero() {
		return s.enqueue(controlResponse(e.RequestID, drivers.Deny, nil, nil)) == nil
	}
	queued := &approval{id: e.RequestID, tool: e.Request.Tool, kind: request.Kind, input: e.Request.Input,
		expires: time.Now().Add(s.approvalTTL), questions: request.Questions}
	if request.Kind == drivers.KindQuestion {
		queued.expires = time.Now().Add(s.approvalTTL * drivers.QuestionTTLFactor)
	}
	request.Deadline = queued.expires
	if request.Kind == drivers.KindTool {
		if rules := rememberedRule(queued, drivers.AllowAlways); rules != nil {
			request.Rule = ruleText(rules)
			request.AlwaysPersists = s.hooks
		}
	}
	if p.pending == nil {
		p.pending = queued
	} else {
		p.waiting = append(p.waiting, queued)
	}
	return s.emit(drivers.Event{Type: "approval.requested", Approval: &request})
}

func reviewableApproval(dir string, e wireEvent) (drivers.Approval, bool) {
	limit := 32 << 10
	if e.Request.Tool == "ExitPlanMode" {
		limit = maxPlanInput
	}
	if e.Request.Subtype != "can_use_tool" || len(e.Request.Input) > limit {
		return drivers.Approval{}, false
	}
	switch tool := e.Request.Tool; {
	case tool == "AskUserQuestion":
		return questionApproval(e)
	case tool == "ExitPlanMode":
		return planApproval(e)
	case tool == "EnterPlanMode":
		return toolApproval(e)
	case tool == "Bash" || tool == "Task" || tool == "Monitor" || tool == "TaskStop" || strings.HasPrefix(tool, "mcp__"):
		// Only tools of the MCP servers the person has configured; a Read or any
		// built-in tool outside the profile is still refused below.
		return toolApproval(e)
	case tool == "WebSearch" || tool == "WebFetch" || tool == "Skill" || tool == "NotebookEdit":
		if !validExtraToolInput(dir, tool, e.Request.Input) {
			return drivers.Approval{}, false
		}
		return toolApproval(e)
	}
	// ToolSearch and Grep only read: Claude Code runs them without asking, so a
	// request for one is not expected and falls through to the refusal below.
	var input struct {
		Path       string `json:"file_path"`
		Content    string `json:"content"`
		Before     string `json:"old_string"`
		After      string `json:"new_string"`
		ReplaceAll bool   `json:"replace_all"`
	}
	d := json.NewDecoder(strings.NewReader(string(e.Request.Input)))
	// New tool fields require their own review semantics.
	d.DisallowUnknownFields()
	if d.Decode(&input) != nil || input.Path == "" {
		return drivers.Approval{}, false
	}
	path, ok := projectFile(dir, input.Path)
	if !ok {
		return drivers.Approval{}, false
	}
	result := drivers.Approval{ID: e.RequestID, Tool: e.Request.Tool, Path: filepath.ToSlash(path)}
	info, err := os.Lstat(filepath.Join(dir, path))
	switch e.Request.Tool {
	case "Write":
		if input.ReplaceAll {
			return drivers.Approval{}, false
		}
		if os.IsNotExist(err) {
			result.Operation = drivers.CreateFile
			result.After = input.Content
			break
		}
		// Overwriting shows the person the file as it is on disk next to the new
		// text, like an Edit of the whole content. Only small regular text files.
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxOverwrite {
			return drivers.Approval{}, false
		}
		before, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil || len(before) > maxOverwrite || !utf8.Valid(before) || slices.Contains(before, 0) || string(before) == input.Content {
			return drivers.Approval{}, false
		}
		if len(before) == 0 {
			result.Operation = drivers.CreateFile
		} else {
			result.Operation = drivers.EditFile
			result.Before = string(before)
			result.Overwrite = true
		}
		result.After = input.Content
	case "Edit":
		if err != nil || !info.Mode().IsRegular() || input.Before == "" {
			return drivers.Approval{}, false
		}
		result.Operation = drivers.EditFile
		result.Before, result.After = input.Before, input.After
		result.ReplaceAll = input.ReplaceAll
	default:
		return drivers.Approval{}, false
	}
	return result, true
}

// maxOverwrite bounds a file Write may replace: the review holds both texts.
const maxOverwrite = 24 << 10

// projectFile returns the project-relative path of a file the agent names, or
// false when it leaves the folder, directly or through a link in its parents.
func projectFile(dir, name string) (string, bool) {
	path := name
	if filepath.IsAbs(path) {
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return "", false
		}
		path = rel
	}
	path = filepath.Clean(path)
	if !filepath.IsLocal(path) || path == "." {
		return "", false
	}
	parent, err := filepath.EvalSymlinks(filepath.Join(dir, filepath.Dir(path)))
	if err != nil {
		return "", false
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(root, parent)
	if err != nil || !filepath.IsLocal(rel) || filepath.Clean(parent) != filepath.Join(root, filepath.Dir(path)) {
		return "", false
	}
	return path, true
}

// validExtraToolInput checks the parameters of WebSearch, WebFetch, Skill and
// NotebookEdit against the fields each one is known to have. A field this
// driver does not know is refused: it would change what the person approves.
func validExtraToolInput(dir, tool string, raw json.RawMessage) bool {
	strict := func(v any) bool {
		d := json.NewDecoder(strings.NewReader(string(raw)))
		d.DisallowUnknownFields()
		return d.Decode(v) == nil
	}
	short := func(s string, max int) bool { return s != "" && len(s) <= max && utf8.ValidString(s) }
	switch tool {
	case "WebSearch":
		var in struct {
			Query   string   `json:"query"`
			Allowed []string `json:"allowed_domains"`
			Blocked []string `json:"blocked_domains"`
			// Mode is how deep the CLI searches ("extended"); it changes no target.
			Mode string `json:"mode"`
		}
		return strict(&in) && short(in.Query, 500) && len(in.Allowed) <= 20 && len(in.Blocked) <= 20 &&
			len(in.Mode) <= 32 && catalogLabel.MatchString(in.Mode)
	case "WebFetch":
		var in struct {
			URL    string `json:"url"`
			Prompt string `json:"prompt"`
		}
		if !strict(&in) || !short(in.URL, 2048) || len(in.Prompt) > 2000 || !utf8.ValidString(in.Prompt) {
			return false
		}
		u, err := url.Parse(in.URL)
		return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
	case "Skill":
		var in struct {
			Skill string `json:"skill"`
			Args  string `json:"args"`
		}
		return strict(&in) && short(in.Skill, 128) && len(in.Args) <= 2000 && utf8.ValidString(in.Args)
	case "NotebookEdit":
		var in struct {
			Path   string `json:"notebook_path"`
			CellID string `json:"cell_id"`
			Source string `json:"new_source"`
			Type   string `json:"cell_type"`
			Mode   string `json:"edit_mode"`
		}
		if !strict(&in) || !utf8.ValidString(in.Source+in.CellID) || len(in.CellID) > 128 {
			return false
		}
		switch in.Type {
		case "", "code", "markdown":
		default:
			return false
		}
		switch in.Mode {
		case "", "replace", "insert", "delete":
		default:
			return false
		}
		path, ok := projectFile(dir, in.Path)
		return ok && strings.EqualFold(filepath.Ext(path), ".ipynb") && !drivers.ForbiddenPath(filepath.ToSlash(path)) &&
			!drivers.NeedsReview(path)
	}
	return false
}

// maxWaiting bounds the requests that can wait behind the current one.
const maxWaiting = 16

// maxReply is the largest agent reply kept whole; a longer one is cut with an ellipsis.
const maxReply = 256 << 10

const maxTodos, maxTodoText = 50, 200

// parseTodos reads the TodoWrite input into the lines worth showing: text and
// status only, bounded in count and length. Anything else is dropped.
func parseTodos(input json.RawMessage) []drivers.Todo {
	var in struct {
		Todos []struct {
			Content string `json:"content"`
			Status  string `json:"status"`
		} `json:"todos"`
	}
	if json.Unmarshal(input, &in) != nil {
		return nil
	}
	out := make([]drivers.Todo, 0, len(in.Todos))
	for _, t := range in.Todos {
		if len(out) == maxTodos {
			break
		}
		switch t.Status {
		case "pending", "in_progress", "completed":
		default:
			continue
		}
		text := strings.TrimSpace(t.Content)
		if text == "" {
			continue
		}
		if len(text) > maxTodoText {
			text = strings.ToValidUTF8(text[:maxTodoText], "") + "…"
		}
		out = append(out, drivers.Todo{Text: text, Status: t.Status})
	}
	return out
}

const maxJobs, maxJobText = 20, 200

// parseJobs keeps only what the panel shows about each background job.
func parseJobs(e wireEvent) []drivers.Job {
	jobs := make([]drivers.Job, 0, len(e.Tasks))
	for _, t := range e.Tasks {
		if len(jobs) == maxJobs {
			break
		}
		if t.ID == "" {
			continue
		}
		kind := "other"
		switch kindText := strings.ToLower(t.Type); {
		case strings.Contains(kindText, "bash") || strings.Contains(kindText, "shell"):
			kind = "command"
		case strings.Contains(kindText, "agent"):
			kind = "agent"
		}
		text := strings.TrimSpace(t.Description)
		if len(text) > maxJobText {
			text = strings.ToValidUTF8(text[:maxJobText], "") + "…"
		}
		jobs = append(jobs, drivers.Job{ID: t.ID, Kind: kind, Description: text})
	}
	return jobs
}

// applyTaskResult updates the task list from the result of TaskCreate or
// TaskUpdate and says whether the list changed. Results of other tools have
// other shapes and are ignored.
func (p *protocolState) applyTaskResult(raw json.RawMessage) bool {
	if len(raw) == 0 || raw[0] != '{' {
		return false
	}
	var r struct {
		Task *struct {
			ID      string `json:"id"`
			Subject string `json:"subject"`
		} `json:"task"`
		Success      bool   `json:"success"`
		TaskID       string `json:"taskId"`
		StatusChange *struct {
			To string `json:"to"`
		} `json:"statusChange"`
	}
	if json.Unmarshal(raw, &r) != nil {
		return false
	}
	switch {
	case r.Task != nil && r.Task.ID != "" && strings.TrimSpace(r.Task.Subject) != "":
		if len(p.tasks) >= maxTodos {
			return false
		}
		text := strings.TrimSpace(r.Task.Subject)
		if len(text) > maxTodoText {
			text = strings.ToValidUTF8(text[:maxTodoText], "") + "…"
		}
		p.tasks = append(p.tasks, drivers.Todo{ID: r.Task.ID, Text: text, Status: "pending"})
		return true
	case r.Success && r.TaskID != "" && r.StatusChange != nil:
		for i := range p.tasks {
			if p.tasks[i].ID != r.TaskID {
				continue
			}
			switch r.StatusChange.To {
			case "pending", "in_progress", "completed":
				p.tasks[i].Status = r.StatusChange.To
			case "deleted":
				p.tasks = slices.Delete(p.tasks, i, i+1)
			default:
				return false
			}
			return true
		}
	}
	return false
}

// validSessionID keeps an agent-reported id only when it has the UUID shape.
func validSessionID(id string) string {
	if sessionIDPattern.MatchString(id) {
		return id
	}
	return ""
}

// contextWindow is the largest context window among the models the turn used.
func (p *protocolState) contextWindow(e wireEvent) *int64 {
	var window int64
	for _, m := range e.ModelUsage {
		window = max(window, m.ContextWindow)
	}
	if window <= 0 {
		return nil
	}
	return &window
}

func (p *protocolState) contextUsed() *int64 {
	used := p.lastContext
	p.lastContext = 0
	if used <= 0 {
		return nil
	}
	return &used
}
