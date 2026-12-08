package session

import (
	"context"
	"errors"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestSetPermissionsOnlyAcceptsAskAndRead(t *testing.T) {
	c := &chat{running: true, capabilities: drivers.Capabilities{Approvals: true, Diff: true}}
	for _, level := range []string{"", "write", "auto", "bypass"} {
		if err := c.setPermissions(context.Background(), level, false); !errors.Is(err, drivers.ErrInvalid) {
			t.Fatalf("%q = %v", level, err)
		}
	}
	if err := c.setPermissions(context.Background(), "read", false); err != nil || !c.readOnly {
		t.Fatalf("read: %v readOnly=%v", err, c.readOnly)
	}
	if err := c.setPermissions(context.Background(), "ask", false); err != nil || c.readOnly {
		t.Fatalf("ask: %v readOnly=%v", err, c.readOnly)
	}
}

func TestSetPermissionsNeedsAnEditCapableOpenChat(t *testing.T) {
	if err := (&chat{running: true}).setPermissions(context.Background(), "read", false); !errors.Is(err, drivers.ErrUnsupported) {
		t.Fatalf("no approvals: %v", err)
	}
	c := &chat{capabilities: drivers.Capabilities{Approvals: true, Diff: true}}
	if err := c.setPermissions(context.Background(), "read", false); !errors.Is(err, drivers.ErrClosed) {
		t.Fatalf("closed: %v", err)
	}
}

func TestReadOnlyChatDeniesEditRequests(t *testing.T) {
	c := &chat{running: true, readOnly: true, approvalsSeen: map[string]struct{}{}, capabilities: drivers.Capabilities{Approvals: true, Diff: true}}
	register, deny := c.trackApproval(&drivers.Approval{ID: "req-1", Operation: drivers.EditFile, Path: "/x", Before: "a", After: "b"})
	if register || !deny {
		t.Fatalf("register=%v deny=%v", register, deny)
	}
	if c.pending != nil {
		t.Fatal("a refused request must not become pending")
	}
}

func TestPermissionLevelsDependOnTheAgent(t *testing.T) {
	editing := &chat{capabilities: drivers.Capabilities{Approvals: true, Diff: true}}
	if got := editing.permissionLevels(); len(got) != 2 || got[0] != "ask" || got[1] != "read" {
		t.Fatalf("editing agent = %v", got)
	}
	if got := (&chat{capabilities: drivers.Capabilities{Chat: true}}).permissionLevels(); got != nil {
		t.Fatalf("conversation-only agent = %v", got)
	}
}

func TestActivityReflectsWhoIsWaitingForWhom(t *testing.T) {
	cases := []struct {
		name string
		chat *chat
		want string
	}{
		{"closed", &chat{}, ""},
		{"idle", &chat{running: true}, "idle"},
		{"working", &chat{running: true, busy: true}, "working"},
		{"blocked", &chat{running: true, busy: true, pending: &pendingChatApproval{}}, "blocked"},
	}
	for _, tc := range cases {
		if got := tc.chat.activity(); got != tc.want {
			t.Fatalf("%s = %q, want %q", tc.name, got, tc.want)
		}
	}
}

type modeSession struct {
	drivers.Session
	modes []string
	err   error
}

func (s *modeSession) SetPermissionMode(_ context.Context, mode string) error {
	s.modes = append(s.modes, mode)
	return s.err
}

func nativeChat(session drivers.Session) *chat {
	return &chat{running: true, session: session,
		capabilities: drivers.Capabilities{Approvals: true, Diff: true, PermissionModes: []string{"manual", "plan", "acceptEdits", "auto", "bypassPermissions"}}}
}

func TestNativeModesAreAppliedByTheAgentAndOnlyThoseItDeclares(t *testing.T) {
	session := &modeSession{}
	c := nativeChat(session)
	if err := c.setPermissions(context.Background(), "plan", false); err != nil || c.permissionMode != "plan" || len(session.modes) != 1 {
		t.Fatalf("plan: %v mode=%q calls=%v", err, c.permissionMode, session.modes)
	}
	for _, level := range []string{"ask", "read", "dontAsk", ""} {
		if err := c.setPermissions(context.Background(), level, true); !errors.Is(err, drivers.ErrInvalid) {
			t.Fatalf("%q = %v", level, err)
		}
	}
	if got := c.permissionLevels(); len(got) != 5 || got[0] != "manual" {
		t.Fatalf("levels = %v", got)
	}
}

func TestBypassNeedsExplicitConfirmationEveryTime(t *testing.T) {
	session := &modeSession{}
	c := nativeChat(session)
	if err := c.setPermissions(context.Background(), "bypassPermissions", false); !errors.Is(err, drivers.ErrInvalid) || len(session.modes) != 0 {
		t.Fatalf("unconfirmed bypass: %v calls=%v", err, session.modes)
	}
	if err := c.setPermissions(context.Background(), "bypassPermissions", true); err != nil || c.permissionMode != "bypassPermissions" {
		t.Fatalf("confirmed bypass: %v mode=%q", err, c.permissionMode)
	}
}

func TestAFailedModeChangeKeepsTheCurrentMode(t *testing.T) {
	c := nativeChat(&modeSession{err: drivers.ErrUnavailable})
	c.permissionMode = "plan"
	if err := c.setPermissions(context.Background(), "acceptEdits", false); err == nil || c.permissionMode != "plan" {
		t.Fatalf("err=%v mode=%q", err, c.permissionMode)
	}
}
