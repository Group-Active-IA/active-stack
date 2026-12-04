package codex

import (
	"context"
	"os"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type nativeWindow struct {
	UsedPercent        *float64
	WindowDurationMins *int64
	ResetsAt           *int64
}

func quotaWindow(raw *nativeWindow) *drivers.QuotaWindow {
	if raw == nil || raw.UsedPercent == nil || *raw.UsedPercent < 0 || *raw.UsedPercent > 100 {
		return nil
	}
	result := &drivers.QuotaWindow{RemainingPercent: 100 - *raw.UsedPercent}
	if raw.WindowDurationMins != nil && *raw.WindowDurationMins > 0 {
		result.WindowDurationMins = raw.WindowDurationMins
	}
	if raw.ResetsAt != nil && *raw.ResetsAt > 0 {
		result.ResetsAt = raw.ResetsAt
	}
	return result
}

func (d Driver) ReadQuota(ctx context.Context) (drivers.Quota, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	client, err := d.connect(ctx, os.TempDir(), nil, chatPolicy{})
	if err != nil {
		return drivers.Quota{}, err
	}
	defer client.Close()
	var response struct {
		RateLimits struct {
			Primary   *nativeWindow
			Secondary *nativeWindow
		}
	}
	if err := client.request(ctx, "account/rateLimits/read", map[string]any{}, &response); err != nil {
		return drivers.Quota{}, err
	}
	return drivers.Quota{
		Primary: quotaWindow(response.RateLimits.Primary), Secondary: quotaWindow(response.RateLimits.Secondary),
	}, nil
}

var _ drivers.QuotaProvider = Driver{}
