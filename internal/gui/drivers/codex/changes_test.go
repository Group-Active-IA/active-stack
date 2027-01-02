package codex

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func testChange(path, kind, diff string) fileChange {
	out := fileChange{Path: path, Diff: diff}
	out.Kind.Type = kind
	return out
}

func TestReviewableChangeRequiresExactLocalPreimage(t *testing.T) {
	dir := t.TempDir()
	content := "before\nunique\nafter\n"
	diff := "@@ -1,3 +1,3 @@\n before\n-unique\n+nuevo\n after\n"
	path := "original.txt"
	if err := os.WriteFile(filepath.Join(dir, path), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	change := testChange(path, "update", diff)
	a, ok := reviewableChange(dir, change, "id")
	if !ok || a.Operation != drivers.EditFile || a.Before != content || a.After != "before\nnuevo\nafter\n" {
		t.Fatalf("invalid exact preview: %+v", a)
	}
	for _, change := range []fileChange{
		testChange(path, "update", strings.ReplaceAll(diff, "unique", "different")),
		testChange(path, "update", diff+diff),
		testChange(path, "add", "overwrite\n"),
		testChange(".codex/config.toml", "add", "unsafe\n"),
		testChange("../elsewhere.txt", "add", "unsafe\n"),
		testChange(path, "delete", ""),
	} {
		if _, ok := reviewableChange(dir, change, "id"); ok {
			t.Fatalf("ambiguous or unavailable change accepted: %+v", change)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, path), []byte(content+content), 0600); err != nil {
		t.Fatal(err)
	}
	if _, ok := reviewableChange(dir, change, "id"); ok {
		t.Fatal("ambiguous duplicate preimage was accepted")
	}
}

func TestRequestsRequireMatchingItemAndDenyEscalationAndDuplicates(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	turn := newTurn()
	turn.identify("turn")
	c := &conversation{
		ctx: ctx, stop: cancel, dir: t.TempDir(), thread: "thread", turn: turn,
		send: make(chan any, 16), events: make(chan drivers.Event, 16),
		changes: make(map[itemKey]fileChange), seen: make(map[itemKey]bool),
	}
	defer c.clearPermission()
	key := itemKey{"thread", "turn", "file-item"}
	c.changes[key] = testChange("review.txt", "add", "exact\n")
	native := rpcMessage{ID: json.RawMessage("9"), Method: "item/fileChange/requestApproval"}
	n := notification{ThreadID: key.thread, TurnID: key.turn, ItemID: key.item}
	wrong := n
	wrong.TurnID = "wrong-turn"
	c.handleRequest(native, wrong)
	expectDecline(t, c)
	expectNotice(t, c)
	grant := "."
	wrong = n
	wrong.GrantRoot = &grant
	c.handleRequest(native, wrong)
	expectDecline(t, c)
	expectNotice(t, c)
	c.handleRequest(rpcMessage{ID: json.RawMessage("7"), Method: "item/commandExecution/requestApproval"}, n)
	expectDecline(t, c)
	c.handleRequest(native, n)
	if len(c.events) != 1 || len(c.send) != 0 {
		t.Fatal("valid change must wait for the user")
	}
	approval := (<-c.events).Approval
	c.handleRequest(native, n)
	expectDecline(t, c)
	if err := c.Decide(ctx, approval.ID, drivers.Allow); !errors.Is(err, drivers.ErrRequestGone) {
		t.Fatalf("duplicate left an active approval: %v", err)
	}
}

func expectNotice(t *testing.T, c *conversation) {
	t.Helper()
	select {
	case event := <-c.events:
		if event.Type != drivers.EditDeclined {
			t.Fatalf("expected a notice: %+v", event)
		}
	default:
		t.Fatal("an unseen edit was declined without a notice")
	}
}

func expectDecline(t *testing.T, c *conversation) {
	t.Helper()
	select {
	case reply := <-c.send:
		raw, err := json.Marshal(reply)
		if err != nil || !strings.Contains(string(raw), `"decision":"decline"`) {
			t.Fatalf("expected a declined request: %s", raw)
		}
	default:
		t.Fatal("missing decline")
	}
}
