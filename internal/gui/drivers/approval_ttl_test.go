package drivers

import (
	"testing"
	"time"
)

func TestApprovalsWaitFiveMinutes(t *testing.T) {
	if ApprovalTTL != 5*time.Minute {
		t.Fatalf("ttl = %v", ApprovalTTL)
	}
}
