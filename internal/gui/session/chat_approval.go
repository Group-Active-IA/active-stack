package session

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	approvalLifetime   = 5 * time.Minute
	maxQueuedApprovals = 16
	maxApprovalText    = 32 << 10
	maxApprovalFile    = 1 << 20
	maxApprovalIDs     = 1024
)

var approvalID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:-]{0,127}$`)

type pendingChatApproval struct {
	drivers.Approval
	ExpiresAt time.Time `json:"expiresAt"`
	timer     *time.Timer
}

// Only normalize and display mediated, specific file changes. This review
// does not claim to constrain a process with wider native permissions.
func validateApproval(directory string, approval drivers.Approval) bool {
	file := approval.Path
	if !fs.ValidPath(file) || file == "." || len(file) > 1024 || strings.ContainsAny(file, "\\\x00:") ||
		len(approval.Before)+len(approval.After) > maxApprovalText || !utf8.ValidString(file+approval.Before+approval.After) ||
		strings.ContainsRune(approval.Before+approval.After, 0) {
		return false
	}
	// The same list the automatic approval uses, so no mode lets through what review refuses.
	if drivers.ForbiddenPath(file) {
		return false
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return false
	}
	defer root.Close()
	platformPath, err := filepath.Localize(file)
	if err != nil {
		return false
	}
	for dir := path.Dir(file); dir != "."; dir = path.Dir(dir) {
		info, err := root.Lstat(filepath.FromSlash(dir))
		if err != nil || !info.IsDir() {
			return false
		}
	}
	info, err := root.Lstat(platformPath)
	switch approval.Operation {
	case drivers.CreateFile:
		// A new file, or an existing empty one a Write fills in.
		return approval.Before == "" && !approval.ReplaceAll &&
			(errors.Is(err, fs.ErrNotExist) || (err == nil && info.Mode().IsRegular() && info.Size() == 0))
	case drivers.EditFile:
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxApprovalFile ||
			approval.Before == "" || approval.After == approval.Before {
			return false
		}
		f, err := root.Open(platformPath)
		if err != nil {
			return false
		}
		defer f.Close()
		opened, err := f.Stat()
		if err != nil || !os.SameFile(info, opened) {
			return false
		}
		content, err := io.ReadAll(io.LimitReader(f, maxApprovalFile+1))
		return err == nil && len(content) <= maxApprovalFile && utf8.Valid(content) &&
			!slices.Contains(content, 0) && contentMatches(content, approval)
	}
	return false
}

func (c *chat) clearApproval() {
	if c.pending != nil {
		c.pending.timer.Stop()
		c.pending = nil
	}
}

func (c *chat) trackApproval(a *drivers.Approval) (register, deny bool) {
	if a == nil || !approvalID.MatchString(a.ID) {
		return false, false
	}
	if _, seen := c.approvalsSeen[a.ID]; seen {
		return false, false
	}
	if len(c.approvalsSeen) >= maxApprovalIDs {
		c.reportUnseenEdit(a)
		return false, true
	}
	c.approvalsSeen[a.ID] = struct{}{}
	if c.readOnly && a.Kind != drivers.KindQuestion {
		c.appendEvent(drivers.Event{Type: "approval.decision", RequestID: a.ID, Decision: drivers.Deny, Reason: "readOnly"})
		return false, true
	}
	if !c.capabilities.Approvals || !c.capabilities.Diff || !validApproval(c.directory, *a) {
		c.reportUnseenEdit(a)
		return false, true
	}
	if c.pending != nil {
		// Another request is on screen: this one waits its turn instead of being refused.
		if len(c.queue) >= maxQueuedApprovals {
			c.reportUnseenEdit(a)
			return false, true
		}
		queued := *a
		c.queue = append(c.queue, &queued)
		return false, false
	}
	c.activate(a)
	return true, false
}

// reportUnseenEdit leaves a notice of a file edit refused without showing it.
func (c *chat) reportUnseenEdit(a *drivers.Approval) {
	if a.Kind == drivers.KindFile {
		c.appendEvent(drivers.Event{Type: drivers.EditDeclined, Detail: drivers.ShownPath(a.Path)})
	}
}

// activate makes a request the one the person sees and starts its time limit.
// Called with the chat mutex held and no request pending.
func (c *chat) activate(a *drivers.Approval) {
	ttl := c.approvalTTL
	if a.Kind == drivers.KindQuestion {
		ttl *= drivers.QuestionTTLFactor
	}
	expires := time.Now().Add(ttl)
	if !a.Deadline.IsZero() {
		// One time limit: the driver's own, which started when it received the request.
		expires = a.Deadline
		ttl = max(time.Until(expires), 0)
	}
	pending := &pendingChatApproval{Approval: *a, ExpiresAt: expires}
	c.pending = pending
	pending.timer = time.AfterFunc(ttl, func() {
		c.mu.Lock()
		if !c.running || c.pending != pending {
			c.mu.Unlock()
			return
		}
		c.clearApproval()
		c.recordDecision(a.ID, drivers.Deny, "expired")
		c.nextApproval()
		c.mu.Unlock()
		denyChatApproval(c.session, a.ID)
	})
}

// nextApproval shows the next waiting request, if any, once the current one is
// settled. Called with the chat mutex held.
func (c *chat) nextApproval() {
	for c.pending == nil && len(c.queue) > 0 {
		next := c.queue[0]
		c.queue = c.queue[1:]
		if !validApproval(c.directory, *next) {
			// The file changed while it waited: refuse it. The driver may be waiting
			// for the event stream, so the refusal goes out on its own.
			c.recordDecision(next.ID, drivers.Deny, "changed")
			go denyChatApproval(c.session, next.ID)
			continue
		}
		c.activate(next)
		c.appendEvent(drivers.Event{Type: "approval.requested", RequestID: next.ID})
	}
}

// dropApprovals forgets the current request and the waiting ones: the turn
// that asked for them is over.
func (c *chat) dropApprovals(reason string) {
	for _, q := range c.queue {
		c.recordDecision(q.ID, "", reason)
	}
	c.queue = nil
	if c.pending != nil {
		id := c.pending.ID
		c.clearApproval()
		c.recordDecision(id, "", reason)
	}
}

func denyChatApproval(session drivers.Session, id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = session.Decide(ctx, id, drivers.Deny)
}

func (c *chat) recordDecision(id string, decision drivers.Decision, reason string) {
	c.appendEvent(drivers.Event{Type: "approval.decision", RequestID: id, Decision: decision, Reason: reason})
}

// validApproval checks a request by what it is: a file change is validated against the
// folder; a question or a tool call only needs to be of a sensible size.
func validApproval(directory string, a drivers.Approval) bool {
	switch a.Kind {
	case drivers.KindQuestion:
		return len(a.Questions) > 0 && len(a.Questions) <= 4 && a.Path == "" && a.Before == "" && a.After == ""
	case drivers.KindPlan:
		return a.Tool == "ExitPlanMode" && strings.TrimSpace(a.Plan) != "" && len(a.Plan) <= maxApprovalText && utf8.ValidString(a.Plan) &&
			a.Path == "" && a.Before == "" && a.After == "" && a.Input == ""
	case drivers.KindTool:
		return a.Tool != "" && len(a.Tool) <= 200 && len(a.Input) <= 4<<10 && len(a.Rule) <= 4<<10 && utf8.ValidString(a.Tool+a.Input+a.Rule)
	default:
		return validateApproval(directory, a)
	}
}

// answer passes the person's answers to a pending question. A question is answered,
// never "allowed", so decide refuses it.
func (c *chat) answer(ctx context.Context, id string, answers map[string]string) error {
	if !approvalID.MatchString(id) || len(answers) == 0 || len(answers) > 4 {
		return drivers.ErrInvalid
	}
	session, ok := c.session.(drivers.AnswerSession)
	if !ok {
		return drivers.ErrUnsupported
	}
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		return drivers.ErrClosed
	}
	pending := c.pending
	if pending == nil || pending.ID != id || pending.Kind != drivers.KindQuestion {
		c.mu.Unlock()
		return drivers.ErrRequestGone
	}
	if !time.Now().Before(pending.ExpiresAt) {
		c.clearApproval()
		c.recordDecision(id, drivers.Deny, "expired")
		c.nextApproval()
		c.mu.Unlock()
		denyChatApproval(c.session, id)
		return drivers.ErrRequestGone
	}
	c.clearApproval()
	c.nextApproval()
	c.mu.Unlock()
	delivery, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	err := session.Answer(delivery, id, answers)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		c.recordDecision(id, "", "deliveryFailed")
		return err
	}
	c.recordDecision(id, drivers.Allow, "answered")
	return nil
}

func (c *chat) decide(ctx context.Context, id string, decision drivers.Decision) error {
	if !approvalID.MatchString(id) || (decision != drivers.Allow && decision != drivers.Deny && !decision.Remembers()) ||
		(decision.Remembers() && !c.capabilities.RememberPermissions) {
		return drivers.ErrInvalid
	}
	if !c.capabilities.Approvals || !c.capabilities.Diff {
		return drivers.ErrUnsupported
	}
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		return drivers.ErrClosed
	}
	pending := c.pending
	if pending == nil || pending.ID != id {
		c.mu.Unlock()
		return drivers.ErrRequestGone
	}
	if err := ctx.Err(); err != nil {
		c.mu.Unlock()
		return err
	}
	if decision.Remembers() && (pending.Kind != drivers.KindTool || pending.Rule == "" ||
		(decision == drivers.AllowAlways && !pending.AlwaysPersists)) {
		// Only a tool call with a rule to save is remembered; a file change is
		// reviewed every time. The request stays on screen so the person can still
		// allow or deny it once.
		c.mu.Unlock()
		return drivers.ErrInvalid
	}
	c.clearApproval()
	c.nextApproval()
	reason := ""
	if !time.Now().Before(pending.ExpiresAt) {
		reason = "expired"
	} else if decision.Allows() && !validApproval(c.directory, pending.Approval) {
		reason = "changed"
	}
	if reason != "" {
		c.recordDecision(id, drivers.Deny, reason)
		c.mu.Unlock()
		denyChatApproval(c.session, id)
		return drivers.ErrRequestGone
	}
	c.mu.Unlock()
	// Deliver the consumed decision once even if the initiating browser
	// disconnects. Keep delivery bounded and close on an ambiguous timeout.
	delivery, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	err := c.session.Decide(delivery, id, decision)
	if err != nil && delivery.Err() != nil {
		_ = c.session.Close()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		c.recordDecision(id, "", "deliveryFailed")
		return err
	}
	c.recordDecision(id, decision, "user")
	return nil
}

// maxReplacements bounds how many places one replace-all edit may change.
const maxReplacements = 200

// occurrencesOK: a plain edit needs its text exactly once; a replace-all edit
// needs it at least once, and not more times than the person can review.
func contentMatches(content []byte, a drivers.Approval) bool {
	if a.Overwrite {
		// A Write replaces everything: what was shown must be all that is there.
		return !a.ReplaceAll && string(content) == a.Before
	}
	return occurrencesOK(content, a)
}

func occurrencesOK(content []byte, a drivers.Approval) bool {
	n := bytes.Count(content, []byte(a.Before))
	if a.ReplaceAll {
		return n >= 1 && n <= maxReplacements
	}
	return n == 1
}
