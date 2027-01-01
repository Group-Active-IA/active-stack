package verify

import (
	"context"
	"fmt"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/model"
)

// BuildHook constructs a func() error suitable for install.Options.VerifyHook.
//
// It assembles a harness-aware check set from harnesses × adapters, runs them,
// builds the report, and returns:
//   - nil when every check passed or was skipped.
//   - *Warnings when only soft checks failed. It does not undo the install.
//   - another error when at least one hard check failed. It triggers rollback of
//     the Apply stage in the pipeline.
//
// Import-cycle guard: BuildHook accepts verify.Adapter (a local minimal
// interface) so that internal/verify does NOT import internal/agents.
// Concrete adapters from internal/agents satisfy verify.Adapter by structural
// typing without modification.
func BuildHook(harnesses []model.Harness, adapters []Adapter, homeDir string, opts ...Option) func() error {
	return func() error {
		ctx := context.Background()

		// Collect all checks for every (harness × adapter) combination.
		var checks []Check
		for _, h := range harnesses {
			checks = append(checks, ChecksForHarness(h, adapters, homeDir, opts...)...)
		}

		results := RunChecks(ctx, checks)
		report := BuildReport(results)

		if !report.Ready {
			rendered := RenderReport(report)
			return fmt.Errorf("post-install verification failed (%d check(s) failed):\n%s",
				report.Failed, rendered)
		}
		if report.Warnings > 0 {
			warnings := &Warnings{}
			for _, check := range report.Checks {
				if check.Status == CheckStatusWarning {
					warnings.Checks = append(warnings.Checks, check)
				}
			}
			return warnings
		}
		return nil
	}
}

// Warnings are the soft checks that failed in an install that is otherwise fine.
type Warnings struct{ Checks []CheckResult }

func (w *Warnings) Error() string {
	lines := make([]string, len(w.Checks))
	for i, check := range w.Checks {
		lines[i] = check.ID
		if check.Description != "" {
			lines[i] += " - " + check.Description
		}
		if check.Error != "" {
			lines[i] += " (" + check.Error + ")"
		}
	}
	return strings.Join(lines, "; ")
}
