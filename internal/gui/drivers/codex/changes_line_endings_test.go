package codex

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestReviewableChangeAcceptsWindowsLineEndings(t *testing.T) {
	for _, tc := range []struct {
		name, file, diff, before, after string
		endings                         bool
	}{
		{"windows file", "a\r\nb\r\nc\r\n", "@@ -1,3 +1,3 @@\n a\r\n-b\r\n+X\r\n c\r\n", "a\r\nb\r\nc\r\n", "a\r\nX\r\nc\r\n", false},
		{"distant windows line", "a\nb\nc\nd\nz\r\n", "@@ -1,3 +1,3 @@\n a\n-b\n+X\n c\n", "a\nb\nc\n", "a\nX\nc\n", false},
		{"second half of a windows file", "a\r\nb\r\nc\r\n", "@@ -2,2 +2,2 @@\n b\r\n-c\r\n+X\r\n", "b\r\nc\r\n", "b\r\nX\r\n", false},
		{"older agent mixes endings", "a\r\nb\r\nc\r\n", "@@ -1,3 +1,3 @@\n a\r\n-b\r\n+X\n c\r\n", "a\r\nb\r\nc\r\n", "a\r\nX\nc\r\n", true},
		{"only the ending changes", "a\r\nb\n", "@@ -1,2 +1,2 @@\n-a\r\n+a\n b\n", "a\r\nb\n", "a\nb\n", true},
		{"removes the windows line of a mixed file", "a\r\nb\n", "@@ -1,2 +1,1 @@\n-a\r\n b\n", "a\r\nb\n", "b\n", true},
		{"two lines swap endings", "a\r\nb\n", "@@ -1,2 +1,2 @@\n-a\r\n-b\n+a\n+b\r\n", "a\r\nb\n", "a\nb\r\n", true},
		{"an added line hides a conversion", "x\r\ny\n", "@@ -1,2 +1,3 @@\n x\r\n-y\n+y\r\n+z\n", "x\r\ny\n", "x\r\ny\r\nz\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeChangeFile(t, dir, "file.txt", tc.file)
			got, ok := reviewableChange(dir, testChange("file.txt", "update", tc.diff), "id")
			if !ok || got.Before != tc.before || got.After != tc.after || got.LineEndings != tc.endings {
				t.Fatalf("unexpected review (accepted=%v): %+v", ok, got)
			}
		})
	}
	got, ok := reviewableChange(t.TempDir(), testChange("new.txt", "add", "a\r\nb\r\n"), "id")
	if !ok || got.After != "a\r\nb\r\n" || got.LineEndings {
		t.Fatalf("new windows file refused: %+v", got)
	}
}

// A carriage return on its own can hide text in a preview.
func TestReviewableChangeRefusesLoneCarriageReturns(t *testing.T) {
	plain := "@@ -1,2 +1,2 @@\n a\n-b\n+X\n"
	for _, tc := range []struct{ name, kind, file, diff string }{
		{"in the new text", "update", "a\nb\n", "@@ -1,2 +1,2 @@\n a\n-b\n+hidden\rX\n"},
		{"doubled before the line end", "update", "a\nb\n", "@@ -1,2 +1,2 @@\n a\n-b\n+X\r\r\n"},
		{"elsewhere in the file", "update", "a\nb\nhidden\rz\n", plain},
		{"at the end of the file", "update", "a\nb\nz\r", plain},
		{"in a new file", "add", "", "hidden\rX\n"},
		{"at the end of a new file", "add", "", "X\r"},
		{"preimage with another ending", "update", "a\r\nb\r\n", plain},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.kind == "update" {
				writeChangeFile(t, dir, "file.txt", tc.file)
			}
			if got, ok := reviewableChange(dir, testChange("file.txt", tc.kind, tc.diff), "id"); ok {
				t.Fatalf("unsafe change accepted: %+v", got)
			}
		})
	}
}

// What was reviewed must still be there, line endings included, when it is allowed.
func TestApprovalIsRefusedWhenLineEndingsChangeMeanwhile(t *testing.T) {
	c, n := changeConversation(t, testChange("file.txt", "update", "@@ -1,2 +1,2 @@\n a\r\n-b\r\n+X\r\n"))
	writeChangeFile(t, c.dir, "file.txt", "a\r\nb\r\n")
	c.handleRequest(fileChangeRequest("1"), n)
	if len(c.events) != 1 {
		t.Fatal("windows change was not shown")
	}
	approval := (<-c.events).Approval
	writeChangeFile(t, c.dir, "file.txt", "a\nb\n")
	if err := c.Decide(c.ctx, approval.ID, drivers.Allow); !errors.Is(err, drivers.ErrRequestGone) {
		t.Fatalf("stale approval was accepted: %v", err)
	}
	expectDecline(t, c)
}

func TestUnseenDeclinesAreReported(t *testing.T) {
	twoHunks := "@@ -1,1 +1,1 @@\n-a\n+X\n@@ -3,1 +3,1 @@\n-c\n+Y\n"
	for _, tc := range []struct {
		name, path, shown string
		absolute          bool
		prepare           func(*conversation, *notification)
	}{
		{name: "cannot be previewed", path: "file.txt", shown: "file.txt"},
		{name: "absolute path inside the folder", path: "file.txt", absolute: true, shown: "file.txt"},
		{name: "outside the folder", path: "../elsewhere.txt"},
		{name: "name with control characters", path: "a\u202etxt.exe"},
		{name: "several files", path: "file.txt", prepare: func(c *conversation, n *notification) { clear(c.changes) }},
		{name: "another turn", path: "file.txt", prepare: func(c *conversation, n *notification) { n.TurnID = "other" }},
		{name: "planning", path: "file.txt", shown: "file.txt", prepare: func(c *conversation, n *notification) { c.turn.planning = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			change := testChange(tc.path, "update", twoHunks)
			c, n := changeConversation(t, change)
			writeChangeFile(t, c.dir, "file.txt", "a\nb\nc\n")
			if tc.absolute {
				change.Path = filepath.Join(c.dir, tc.path)
				c.changes[itemKey{n.ThreadID, n.TurnID, n.ItemID}] = change
			}
			if tc.prepare != nil {
				tc.prepare(c, &n)
			}
			c.handleRequest(fileChangeRequest("1"), n)
			expectDecline(t, c)
			if len(c.events) != 1 {
				t.Fatalf("expected one notice, got %d", len(c.events))
			}
			if event := <-c.events; event.Type != drivers.EditDeclined || event.Detail != tc.shown {
				t.Fatalf("unexpected notice: %+v", event)
			}
		})
	}
}

// A repeat of an edit the person already saw must not claim that it was hidden.
func TestRepeatedRequestIsNotReportedAsUnseen(t *testing.T) {
	c, n := changeConversation(t, testChange("file.txt", "update", "@@ -1,1 +1,1 @@\n-a\n+X\n"))
	writeChangeFile(t, c.dir, "file.txt", "a\n")
	c.handleRequest(fileChangeRequest("1"), n)
	approval := (<-c.events).Approval
	if err := c.Decide(c.ctx, approval.ID, drivers.Allow); err != nil {
		t.Fatal(err)
	}
	<-c.send
	c.handleRequest(fileChangeRequest("2"), n)
	expectDecline(t, c)
	if len(c.events) != 0 {
		t.Fatalf("misleading notice: %+v", <-c.events)
	}
}

func fileChangeRequest(id string) rpcMessage {
	return rpcMessage{ID: json.RawMessage(id), Method: "item/fileChange/requestApproval"}
}

func changeConversation(t *testing.T, change fileChange) (*conversation, notification) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	turn := newTurn()
	turn.identify("turn")
	c := &conversation{
		ctx: ctx, stop: cancel, dir: t.TempDir(), thread: "thread", turn: turn,
		send: make(chan any, 16), events: make(chan drivers.Event, 16),
		changes: map[itemKey]fileChange{{"thread", "turn", "item"}: change}, seen: make(map[itemKey]bool),
	}
	t.Cleanup(func() { c.clearPermission(); cancel() })
	return c, notification{ThreadID: "thread", TurnID: "turn", ItemID: "item"}
}

func writeChangeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}
