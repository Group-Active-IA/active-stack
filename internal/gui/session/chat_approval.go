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
	approvalLifetime = 45 * time.Second
	maxApprovalText  = 32 << 10
	maxApprovalFile  = 1 << 20
	maxApprovalIDs   = 1024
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
	for _, segment := range strings.Split(file, "/") {
		switch strings.ToLower(segment) {
		case ".git", ".ssh", ".gnupg", ".claude", ".codex", ".opencode", ".env", ".netrc", ".npmrc", ".pypirc":
			return false
		}
		if strings.HasPrefix(strings.ToLower(segment), ".env.") {
			return false
		}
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
		return errors.Is(err, fs.ErrNotExist) && approval.Before == ""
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
			!slices.Contains(content, 0) && bytes.Count(content, []byte(approval.Before)) == 1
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
		return false, true
	}
	c.approvalsSeen[a.ID] = struct{}{}
	if c.readOnly {
		c.appendEvent(drivers.Event{Type: "approval.decision", RequestID: a.ID, Decision: drivers.Deny, Reason: "readOnly"})
		return false, true
	}
	if !c.capabilities.Approvals || !c.capabilities.Diff || c.pending != nil || !validateApproval(c.directory, *a) {
		return false, true
	}
	pending := &pendingChatApproval{Approval: *a, ExpiresAt: time.Now().Add(c.approvalTTL)}
	c.pending = pending
	pending.timer = time.AfterFunc(c.approvalTTL, func() {
		c.mu.Lock()
		if !c.running || c.pending != pending {
			c.mu.Unlock()
			return
		}
		c.clearApproval()
		c.recordDecision(a.ID, drivers.Deny, "expired")
		c.mu.Unlock()
		denyChatApproval(c.session, a.ID)
	})
	return true, false
}

func denyChatApproval(session drivers.Session, id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = session.Decide(ctx, id, drivers.Deny)
}

func (c *chat) recordDecision(id string, decision drivers.Decision, reason string) {
	c.appendEvent(drivers.Event{Type: "approval.decision", RequestID: id, Decision: decision, Reason: reason})
}

func (c *chat) decide(ctx context.Context, id string, decision drivers.Decision) error {
	if !approvalID.MatchString(id) || (decision != drivers.Allow && decision != drivers.Deny) {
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
	c.clearApproval()
	reason := ""
	if !time.Now().Before(pending.ExpiresAt) {
		reason = "expired"
	} else if decision == drivers.Allow && !validateApproval(c.directory, pending.Approval) {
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
