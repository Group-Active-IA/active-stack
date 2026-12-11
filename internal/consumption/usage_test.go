package consumption

import (
	"context"
	"encoding/json"
	"os/exec"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestCostRequiresSufficientNormalizedUsage(t *testing.T) {
	input, cached, written, output := int64(1000), int64(100), int64(0), int64(200)
	u := drivers.Usage{
		Model: "gpt-6.2-sol", Subscription: true, Cumulative: true,
		InputTokens: &input, CachedInputTokens: &cached, CacheWriteInputTokens: &written, OutputTokens: &output,
	}
	if value := cost(&u); value == nil || value.USD != "0.00381000" || value.CheckedOn != "2026-12-11" {
		t.Fatalf("unexpected cost: %+v", value)
	}
	u.CacheWriteInputTokens = nil
	if cost(&u) != nil {
		t.Fatal("unknown cache writes have a price")
	}
	u.CacheWriteInputTokens = &written
	input = 272001
	if cost(&u) != nil {
		t.Fatal("unknown request context composition has a short-context price")
	}
	var store Store
	store.Observe("fixture", "codex", nil, time.Unix(0, 0))
	store.Observe("fixture", "codex", &u, time.Unix(1, 0))
	if result := store.List(); len(result) != 1 || result[0].Usage != &u {
		t.Fatalf("did not replace the session counter: %+v", result)
	}
}

func TestCostPerModelAndUnknownModelHasNoCost(t *testing.T) {
	input, cached, written, output := int64(1000), int64(100), int64(0), int64(200)
	u := drivers.Usage{
		Model: "gpt-6-luna", Subscription: true, Cumulative: true,
		InputTokens: &input, CachedInputTokens: &cached, CacheWriteInputTokens: &written, OutputTokens: &output,
	}
	if value := cost(&u); value == nil || value.USD != "0.00019100" || value.Source != "https://developers.openai.com/api/docs/pricing" {
		t.Fatalf("unexpected luna cost: %+v", value)
	}
	u.Model = "gpt-5.6-luna"
	if value := cost(&u); value == nil || value.USD != "0.00042200" {
		t.Fatalf("unexpected 5.6 luna cost: %+v", value)
	}
	for _, model := range []string{"", "gpt-9-nova", "gpt-6.2-sol-mini"} {
		u.Model = model
		if cost(&u) != nil {
			t.Fatalf("model %q was priced without a table row", model)
		}
	}
}

func TestEvidenceFixturePassesBundledUsageValidator(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		if _, err := exec.LookPath("python"); err != nil {
			t.Skip("Python is required to exercise the bundled validator")
		}
	}
	draft := Draft{
		Branch: "fixture-branch", UsageStatus: "complete",
		Intervals: json.RawMessage(`[{"start":"2026-12-01T12:00:00Z","end":"2026-12-01T12:30:00Z","source":"fixture clock"}]`),
		Rates:     json.RawMessage(`[{"id":"fixture-input","provider":"OpenAI","model":"gpt-6.2-sol","tier":"standard-short-context","category":"input","usd_per_million":"2","source":"https://developers.openai.com/api/docs/models/gpt-6.2-sol","checked_on":"2026-12-01"}]`),
		Usage:     json.RawMessage(`[{"id":"fixture-measurement","source":"synthetic fixture, no delivery coverage","billing":"subscription","rate_id":"fixture-input","tokens":1000}]`),
	}
	var pr mergedPR
	if err := json.Unmarshal([]byte(`{"state":"MERGED","headRefName":"fixture-branch","baseRefName":"main-UI","mergedAt":"2026-12-01T12:35:00Z","mergeCommit":{"oid":"0123456789abcdef0123456789abcdef01234567"},"url":"https://github.com/example/project/pull/1"}`), &pr); err != nil {
		t.Fatal(err)
	}
	report, err := validateReport(context.Background(), draft, pr)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Tokens int    `json:"total_tokens"`
		Cost   string `json:"subscription_api_equivalent_usd"`
	}
	if err := json.Unmarshal(report.Result, &result); err != nil || result.Tokens != 1000 || result.Cost != "0.002000" {
		t.Fatalf("unexpected validator output: %+v, %v", result, err)
	}
	pr.State = "OPEN"
	if _, err := validateReport(context.Background(), draft, pr); err == nil {
		t.Fatal("unmerged evidence was accepted")
	}
}

func TestRemoteAndPullMustMatchRegisteredRepository(t *testing.T) {
	if len(githubPath("https://github.com/org/repo/pull/30")) == 0 ||
		len(githubPath("https://github.com.example.com/org/repo/pull/30")) != 0 ||
		len(githubPath("https://github.com/org/repo/pull/30?override=1")) != 0 ||
		!sameGitHubRepository("git@github.com:org/repo.git", "org/repo") ||
		sameGitHubRepository("https://github.com/other/repo", "org/repo") {
		t.Fatal("invalid repository matching")
	}
}
