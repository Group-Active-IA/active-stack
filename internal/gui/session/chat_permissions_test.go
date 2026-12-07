package session

import (
	"errors"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestSetPermissionsOnlyAcceptsAskAndRead(t *testing.T) {
	c := &chat{running: true, capabilities: drivers.Capabilities{Approvals: true, Diff: true}}
	for _, level := range []string{"", "write", "auto", "bypass"} {
		if err := c.setPermissions(level); !errors.Is(err, drivers.ErrInvalid) {
			t.Fatalf("%q = %v", level, err)
		}
	}
	if err := c.setPermissions("read"); err != nil || !c.readOnly {
		t.Fatalf("read: %v readOnly=%v", err, c.readOnly)
	}
	if err := c.setPermissions("ask"); err != nil || c.readOnly {
		t.Fatalf("ask: %v readOnly=%v", err, c.readOnly)
	}
}

func TestSetPermissionsNeedsAnEditCapableOpenChat(t *testing.T) {
	if err := (&chat{running: true}).setPermissions("read"); !errors.Is(err, drivers.ErrUnsupported) {
		t.Fatalf("no approvals: %v", err)
	}
	c := &chat{capabilities: drivers.Capabilities{Approvals: true, Diff: true}}
	if err := c.setPermissions("read"); !errors.Is(err, drivers.ErrClosed) {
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
