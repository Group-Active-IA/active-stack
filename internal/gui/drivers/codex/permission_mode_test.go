package codex

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestPermissionModesAreCodexPresets(t *testing.T) {
	want := []string{"read-only", "workspace-write", "danger-full-access"}
	if got := New("codex").Capabilities().PermissionModes; !slices.Equal(got, want) {
		t.Fatalf("modes = %v, want %v", got, want)
	}
	for _, mode := range want {
		if _, ok := modePolicies[mode]; !ok {
			t.Fatalf("mode %q has no policy", mode)
		}
	}
	if p := modePolicies["danger-full-access"]; p.approval != "never" || p.sandbox != "dangerFullAccess" {
		t.Fatalf("danger preset = %+v", p)
	}
}

func TestSetPermissionModeRejectsUnknown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := &conversation{ctx: ctx}
	if err := c.SetPermissionMode(ctx, "auto"); !errors.Is(err, drivers.ErrInvalid) {
		t.Fatalf("unknown mode err = %v", err)
	}
	if err := c.SetPermissionMode(ctx, "workspace-write"); err != nil || c.mode != "workspace-write" {
		t.Fatalf("set err = %v mode = %q", err, c.mode)
	}
}
