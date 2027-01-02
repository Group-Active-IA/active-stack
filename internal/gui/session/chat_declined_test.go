package session

import (
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// A file edit the chat refuses on its own must leave a trace the person can read.
func TestChatReportsEditsRefusedWithoutShowingThem(t *testing.T) {
	capabilities := drivers.Capabilities{Approvals: true, Diff: true}
	for _, tc := range []struct {
		name     string
		approval drivers.Approval
		events   int
		path     string
	}{
		{"missing file", drivers.Approval{ID: "r1", Operation: drivers.EditFile, Path: "missing.txt", Before: "a", After: "b"}, 1, "missing.txt"},
		{"outside the folder", drivers.Approval{ID: "r2", Operation: drivers.EditFile, Path: "../x.txt", Before: "a", After: "b"}, 1, ""},
		{"not a file", drivers.Approval{ID: "r3", Kind: drivers.KindTool}, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &chat{directory: t.TempDir(), capabilities: capabilities, approvalsSeen: map[string]struct{}{}}
			if register, deny := c.trackApproval(&tc.approval); register || !deny {
				t.Fatal("the request must be refused")
			}
			if len(c.events) != tc.events {
				t.Fatalf("got %d notices, want %d", len(c.events), tc.events)
			}
			if tc.events == 1 && (c.events[0].Type != drivers.EditDeclined || c.events[0].Detail != tc.path) {
				t.Fatalf("unexpected notice: %+v", c.events[0].Event)
			}
		})
	}
}
