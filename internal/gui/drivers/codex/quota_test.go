package codex

import (
	"context"
	"os"
	"testing"
)

func TestQuotaWindowPreservesUnknownFields(t *testing.T) {
	used := 13.5
	win := quotaWindow(&nativeWindow{UsedPercent: &used})
	if win == nil || win.RemainingPercent != 86.5 || win.ResetsAt != nil || win.WindowDurationMins != nil {
		t.Fatalf("unexpected normalized quota: %+v", win)
	}
	used = 101
	if quotaWindow(&nativeWindow{UsedPercent: &used}) != nil || quotaWindow(&nativeWindow{}) != nil {
		t.Fatal("missing or out-of-range quota was treated as measured")
	}
}

func TestLiveQuota(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_TEST_CODEX_LIVE") != "1" {
		t.Skip("requires explicitly enabled Codex subscription integration test")
	}
	quota, err := New("codex").ReadQuota(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if quota.Primary == nil || quota.Primary.ResetsAt == nil || quota.Primary.WindowDurationMins == nil {
		t.Fatalf("quota source did not provide a measured primary window")
	}
	t.Logf("Codex primary window normalized; secondary present=%v", quota.Secondary != nil)
}
