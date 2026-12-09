package codex

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// Shapes follow the app server's published JSON schemas
// (codex-rs/app-server-protocol/schema/json).

const (
	maxSkills     = 400
	maxQuestions  = 4
	maxOptions    = 8
	maxPromptText = 600
	maxTarget     = 200
	skillsWait    = 10 * time.Second
)

// codexCommands are the "/" commands the panel can map to a request. The app
// server does not interpret commands typed as text.
var codexCommands = []string{"compact"}

type skillRef struct{ name, path string }

type call struct {
	text    string
	skills  []skillRef
	compact bool
}

// loadSkills asks for the skills of this folder and publishes the menu. A server
// that does not answer leaves only the commands.
func (c *conversation) loadSkills() {
	ctx, cancel := context.WithTimeout(c.ctx, skillsWait)
	defer cancel()
	var listed struct {
		Data []struct {
			Skills []struct {
				Name    string
				Path    string
				Enabled bool
			}
		}
	}
	err := c.request(ctx, "skills/list", map[string]any{"cwds": []string{c.dir}}, &listed)
	skills := map[string]string{}
	if err == nil {
		for _, entry := range listed.Data {
			for _, s := range entry.Skills {
				if s.Enabled && s.Path != "" && validSkillName(s.Name) && len(skills) < maxSkills {
					skills[s.Name] = s.Path
				}
			}
		}
	}
	names := make([]string, 0, len(skills))
	for name := range skills {
		names = append(names, name)
	}
	slices.Sort(names)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.skills = skills
	close(c.skillsReady)
	if !c.closing && c.ctx.Err() == nil {
		c.emit(drivers.Event{Type: "session.commands", Catalog: &drivers.Catalog{
			Commands: slices.Clone(codexCommands), Skills: names, SkillTrigger: "$"}})
	}
}

func validSkillName(name string) bool {
	return name != "" && len(name) <= 64 && !strings.ContainsAny(name, " \t\r\n/$")
}

// parseCall reads "/compact" and "$skill" from the message. A "/" word that is
// neither a command nor a skill of this session is refused, so a mistyped command
// never reaches the agent as text.
func (c *conversation) parseCall(ctx context.Context, text string) (call, error) {
	out := call{text: text}
	if !strings.HasPrefix(text, "/") && !strings.Contains(text, "$") {
		return out, nil
	}
	select {
	case <-c.skillsReady:
	case <-ctx.Done():
		return out, ctx.Err()
	case <-c.ctx.Done():
		return out, drivers.ErrClosed
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if strings.HasPrefix(text, "/") {
		word, rest, _ := strings.Cut(text[1:], " ")
		switch {
		case word == "compact" && strings.TrimSpace(rest) == "":
			out.compact = true
			return out, nil
		case c.skills[word] != "":
			out.text = "$" + word + " " + rest
		default:
			return out, drivers.ErrInvalid
		}
	}
	seen := map[string]bool{}
	for _, field := range strings.Fields(out.text) {
		name, isSkill := strings.CutPrefix(field, "$")
		if isSkill && !seen[name] && c.skills[name] != "" {
			seen[name] = true
			out.skills = append(out.skills, skillRef{name, c.skills[name]})
		}
	}
	return out, nil
}

// toolUsed names what the agent started, with the same labels the chat already
// shows for other agents. Like Claude, it shows paths but not free text: a
// command, a subagent prompt or a search may carry a token, so a command shows
// only its program and the others show nothing.
func toolUsed(n notification) (tool, target string, ok bool) {
	item := n.Item
	switch item.Type {
	case "commandExecution":
		tool, target = "Bash", programName(item.Command)
	case "fileChange":
		tool = "Edit"
		if len(item.Changes) > 0 {
			target = item.Changes[0].Path
		}
	case "mcpToolCall":
		tool = item.Server + "." + item.Tool
	case "dynamicToolCall":
		tool = item.Tool
	case "collabAgentToolCall":
		tool = "Task"
	case "webSearch":
		tool = "WebSearch"
	case "imageView":
		tool, target = "Read", item.Path
	case "contextCompaction":
		tool = "Compact"
	default:
		return "", "", false
	}
	if len(target) > maxTarget {
		target = strings.ToValidUTF8(target[:maxTarget], "") + "…"
	}
	return tool, target, tool != "" && len(tool) <= maxTarget
}

// programName keeps the first word of a command line without its folder, for
// example "npm" from "/usr/bin/npm test --token=…". Leading variable
// assignments ("TOKEN=… npm test") and "env" are skipped: they may hold a
// secret. A word that still looks like an assignment is never shown.
func programName(command string) string {
	rest := command
	for {
		var word string
		word, rest = nextWord(rest)
		if word == "" {
			return ""
		}
		if word == "env" || isAssignment(word) {
			continue
		}
		if i := strings.LastIndexAny(word, `/\`); i >= 0 {
			word = word[i+1:]
		}
		if strings.Contains(word, "=") {
			return ""
		}
		return word
	}
}

// nextWord reads one shell word, joining quoted parts so a quoted folder with
// spaces stays one word.
func nextWord(s string) (word, rest string) {
	s = strings.TrimLeft(s, " \t\r\n")
	var b strings.Builder
	for len(s) > 0 {
		c := s[0]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			return b.String(), s
		case c == '"' || c == '\'':
			quoted, after, _ := strings.Cut(s[1:], string(c))
			b.WriteString(quoted)
			s = after
		default:
			b.WriteByte(c)
			s = s[1:]
		}
	}
	return b.String(), s
}

// isAssignment matches NAME=value, as the shell reads it before a command.
func isAssignment(word string) bool {
	name, _, ok := strings.Cut(word, "=")
	if !ok || name == "" {
		return false
	}
	for i, r := range name {
		if r != '_' && !(r >= 'A' && r <= 'Z') && !(r >= 'a' && r <= 'z') && (i == 0 || !(r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}

type question struct {
	id    string
	rpcID json.RawMessage
	// ids maps each question's text to the id the server expects back.
	ids   map[string]string
	timer *time.Timer
}

// askPerson turns the server's request for input into the chat's question. A
// request for a secret is refused: the panel never handles credentials.
func (c *conversation) askPerson(msg rpcMessage, n notification) {
	var input struct {
		Questions []struct {
			ID       string
			Header   string
			Question string
			IsSecret bool
			Options  []struct{ Label, Description string }
		}
	}
	refuse := func() {
		_ = c.queue(map[string]any{"id": msg.ID, "error": map[string]any{"code": -32602, "message": "Unsupported question"}})
	}
	if json.Unmarshal(msg.Params, &input) != nil || len(input.Questions) == 0 || len(input.Questions) > maxQuestions ||
		!c.active || n.ThreadID != c.thread || c.pending != nil || c.question != nil {
		refuse()
		return
	}
	approval := drivers.Approval{Kind: drivers.KindQuestion, Tool: "requestUserInput"}
	ids := map[string]string{}
	for _, q := range input.Questions {
		if q.IsSecret || q.ID == "" || q.Question == "" || len(q.Question) > maxPromptText || len(q.Header) > 64 ||
			ids[q.Question] != "" || len(q.Options) > maxOptions || !utf8.ValidString(q.Question+q.Header) {
			refuse()
			return
		}
		ids[q.Question] = q.ID
		item := drivers.Question{Question: q.Question, Header: q.Header, Options: []drivers.QuestionOption{}}
		for _, o := range q.Options {
			if o.Label == "" || len(o.Label) > 200 || len(o.Description) > maxPromptText {
				refuse()
				return
			}
			item.Options = append(item.Options, drivers.QuestionOption{Label: o.Label, Description: o.Description})
		}
		approval.Questions = append(approval.Questions, item)
	}
	c.rpcID++
	approval.ID = "codex-" + strconv.FormatInt(c.rpcID, 10)
	q := &question{id: approval.ID, rpcID: msg.ID, ids: ids}
	q.timer = time.AfterFunc(45*time.Second*drivers.QuestionTTLFactor, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.question == q {
			_ = c.reply(nil)
			c.emit(drivers.Event{Type: "approval.resolved", RequestID: q.id, Decision: drivers.Deny, Reason: "expired"})
		}
	})
	c.question = q
	c.emit(drivers.Event{Type: "approval.requested", Approval: &approval})
}

// reply sends the answers, keyed by the server's question ids, and closes the
// question. It runs with c.mu held.
func (c *conversation) reply(answers map[string]string) error {
	q := c.question
	c.clearQuestion()
	out := map[string]any{}
	for text, answer := range answers {
		out[q.ids[text]] = map[string]any{"answers": []string{answer}}
	}
	return c.queue(map[string]any{"id": q.rpcID, "result": map[string]any{"answers": out}})
}

func (c *conversation) clearQuestion() {
	if c.question != nil {
		c.question.timer.Stop()
		c.question = nil
	}
}

// Answer passes the person's answers to the question with the given id.
func (c *conversation) Answer(ctx context.Context, id string, answers map[string]string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	q := c.question
	if q == nil || q.id != id {
		return drivers.ErrRequestGone
	}
	if len(answers) != len(q.ids) {
		return drivers.ErrInvalid
	}
	for text, answer := range answers {
		if q.ids[text] == "" || strings.TrimSpace(answer) == "" || len(answer) > maxPromptText {
			return drivers.ErrInvalid
		}
	}
	return c.reply(answers)
}

var _ drivers.AnswerSession = (*conversation)(nil)
