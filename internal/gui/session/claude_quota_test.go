package session

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestClaudeQuotaCollectorKeepsOnlyValidatedWindows(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	data := `{"transcript_path":"sensitive","session_id":"private","rate_limits":{"five_hour":{"used_percentage":100,"resets_at":1800000720},"seven_day":{"used_percentage":-1},"spend_limit":{"used_percentage":80}}}`
	sample, err := decodeClaudeQuota(strings.NewReader(data), now)
	if err != nil || sample.Primary == nil || sample.Primary.RemainingPercent != 0 ||
		sample.Primary.ResetsAt == nil || *sample.Primary.ResetsAt != 1_800_000_720 ||
		sample.Secondary != nil || sample.ObservedAt != now.UnixNano() {
		t.Fatalf("sample: %+v, %v", sample, err)
	}
	encoded, err := json.Marshal(sample)
	if err != nil || strings.Contains(string(encoded), "sensitive") || strings.Contains(string(encoded), "spend_limit") {
		t.Fatalf("encoded: %s, %v", encoded, err)
	}
	if _, err := decodeClaudeQuota(strings.NewReader(strings.Repeat(" ", claudeQuotaInputLimit+1)), now); err == nil {
		t.Fatal("accepted oversized statusline JSON")
	}
	if _, err := decodeClaudeQuota(strings.NewReader("{} {}"), now); err == nil {
		t.Fatal("accepted multiple statusline documents")
	}
}

func TestClaudeQuotaCaptureExpiresAndRevokes(t *testing.T) {
	if !terminalSupported() {
		t.Skip("native terminals unsupported")
	}
	temp := t.TempDir()
	c, err := newClaudeQuotaStore(temp, filepath.Join(temp, "unused"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.close()
	_, token, err := c.open()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	input := `{"rate_limits":{"five_hour":{"used_percentage":25,"resets_at":1800000120},"seven_day":{"used_percentage":60,"resets_at":1800007200}}}`
	if err := collectClaudeQuota(temp, c.run, token, strings.NewReader(input), now); err != nil {
		t.Fatal(err)
	}
	if err := collectClaudeQuota(temp, c.run, token, strings.NewReader(input), now.Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	assertQuota := func(at time.Time, wantPrimary bool, reason string) {
		t.Helper()
		got := c.read(at)
		if (got.Primary != nil) != wantPrimary || got.Reason != reason || got.ObservedAt != now.Unix() {
			t.Fatalf("%+v", got)
		}
	}
	assertQuota(now, true, "")
	c.revoke(token)
	if err := collectClaudeQuota(temp, c.run, token, strings.NewReader(input), now); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("late write: %v", err)
	}
	assertQuota(now.Add(3*time.Minute), false, "")
	assertQuota(now.Add(claudeQuotaTTL+time.Second), false, "quota_stale")
}

func TestClaudeQuotaCollectorRejectsCallerPathsAndLinks(t *testing.T) {
	home := t.TempDir()
	c, err := newClaudeQuotaStore(home, filepath.Join(home, "unused"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.close()
	_, token, err := c.open()
	if err != nil {
		t.Fatal(err)
	}
	input := `{"rate_limits":{"five_hour":{"used_percentage":10}}}`
	if err := collectClaudeQuota(home, c.run, "../"+token, strings.NewReader(input), time.Now()); !errors.Is(err, ErrInvalid) {
		t.Fatalf("accepted caller path: %v", err)
	}
	t.Run("linked slot", func(t *testing.T) {
		other := t.TempDir()
		link := filepath.Join(c.root.Name(), strings.Repeat("a", 32))
		if err := os.Symlink(other, link); err != nil {
			t.Skipf("directory symlink unavailable: %v", err)
		}
		if err := collectClaudeQuota(home, c.run, filepath.Base(link), strings.NewReader(input), time.Now()); !errors.Is(err, ErrInvalid) {
			t.Fatalf("accepted linked slot: %v", err)
		}
		if _, err := os.Stat(filepath.Join(other, quotaSnapshot)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("linked target was touched: %v", err)
		}
	})
}

func TestClaudeQuotaCollectsAfterAnInterruptedWriter(t *testing.T) {
	if !terminalSupported() {
		t.Skip("native terminals unsupported")
	}
	home := t.TempDir()
	c, err := newClaudeQuotaStore(home, filepath.Join(home, "unused"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.close()
	_, token, err := c.open()
	if err != nil {
		t.Fatal(err)
	}
	slot := c.slots[token]
	if err := slot.WriteFile(quotaPending, []byte("incomplete"), 0o600); err != nil {
		t.Fatal(err)
	}
	locked, err := openQuotaRegularFile(slot, quotaWriterLock, os.O_RDWR)
	if err != nil {
		t.Fatal(err)
	}
	defer locked.Close()
	if !tryClaudeQuotaWriteLock(locked) {
		t.Fatal("could not simulate an active writer")
	}
	input := `{"rate_limits":{"five_hour":{"used_percentage":10}}}`
	now := time.Now()
	if err := collectClaudeQuota(home, c.run, token, strings.NewReader(input), now); err != nil {
		t.Fatal(err)
	}
	if c.read(now).Available {
		t.Fatal("a concurrent writer bypassed the lock")
	}
	if err := locked.Close(); err != nil {
		t.Fatal(err)
	}
	if err := collectClaudeQuota(home, c.run, token, strings.NewReader(input), now); err != nil {
		t.Fatal(err)
	}
	if result := c.read(now); !result.Available || result.Primary == nil || result.Primary.RemainingPercent != 90 {
		t.Fatalf("recovered quota: %+v", result)
	}
}

func TestClaudeQuotaHTTPOptInPreservesTerminalModel(t *testing.T) {
	if !terminalSupported() {
		t.Skip("native terminals unsupported")
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	m := NewManager(workspaceResolver{t.TempDir()}, []Program{
		{ID: claudeAgentID, Bin: bin}, {ID: "codex", Bin: bin},
	})
	t.Cleanup(m.Close)
	m.ConfigureClaudeQuota(home)
	var launchArgs []string
	m.startProcess = func(_ string, args []string, _ string, _, _ uint16) (process, error) {
		launchArgs = args
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	options := httptest.NewRecorder()
	m.ServeTerminals(options, httptest.NewRequest(http.MethodGet, "/api/v1/sessions?projectId=project", nil))
	if options.Code != http.StatusOK || !strings.Contains(options.Body.String(), `"claudeQuotaCapture":true`) {
		t.Fatalf("sessions: %d %s", options.Code, options.Body)
	}
	usage := func(route string) *httptest.ResponseRecorder {
		reply := httptest.NewRecorder()
		m.ServeUsage(reply, httptest.NewRequest(http.MethodGet, route, nil))
		return reply
	}
	if providers := usage("/api/v1/usage"); !strings.Contains(providers.Body.String(), `"id":"claude"`) {
		t.Fatalf("providers: %s", providers.Body)
	}
	if inactive := usage("/api/v1/usage/quota?agent=claude"); !strings.Contains(inactive.Body.String(), `"reason":"quota_unobserved"`) {
		t.Fatalf("inactive: %s", inactive.Body)
	}
	start := func(body string, wantStatus int) Session {
		t.Helper()
		reply := httptest.NewRecorder()
		m.ServeTerminals(reply, httptest.NewRequest(http.MethodPost, "/api/v1/sessions", strings.NewReader(body)))
		if reply.Code != wantStatus {
			t.Fatalf("start: %d %s", reply.Code, reply.Body)
		}
		var out Session
		if wantStatus == http.StatusOK {
			if err := json.Unmarshal(reply.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	start(`{"projectId":"project","agent":"codex","shareClaudeQuota":true}`, http.StatusBadRequest)
	if launchArgs != nil {
		t.Fatal("opt-in was passed to another agent")
	}
	regular := start(`{"projectId":"project","agent":"claude","model":"opus"}`, http.StatusOK)
	if !slices.Equal(withoutSessionID(launchArgs), []string{"--model", "opus"}) || m.claudeQuota != nil {
		t.Fatalf("unsolicited capture args: %v", launchArgs)
	}
	if err := m.Stop(regular.ID); err != nil {
		t.Fatal(err)
	}
	shared := start(`{"projectId":"project","agent":"claude","model":"opus","shareClaudeQuota":true}`, http.StatusOK)
	launchArgs = withoutSessionID(launchArgs)
	if shared.Model != "opus" || len(launchArgs) != 4 || !slices.Equal(launchArgs[:3], []string{"--model", "opus", "--settings"}) {
		t.Fatalf("opt-in launch: %+v %v", shared, launchArgs)
	}
	var settings map[string]json.RawMessage
	if json.Unmarshal([]byte(launchArgs[3]), &settings) != nil || len(settings) != 1 || settings["statusLine"] == nil {
		t.Fatalf("unexpected settings: %v", launchArgs)
	}
	var token string
	for id := range m.claudeQuota.slots {
		token = id
	}
	now := time.Now()
	sample := `{"rate_limits":{"five_hour":{"used_percentage":100}}}`
	if err := collectClaudeQuota(home, m.claudeQuota.run, token, strings.NewReader(sample), now); err != nil {
		t.Fatal(err)
	}
	if err := m.Stop(shared.ID); err != nil {
		t.Fatal(err)
	}
	out := usage("/api/v1/usage/quota?agent=claude")
	var quota quotaResponse
	if err := json.Unmarshal(out.Body.Bytes(), &quota); err != nil || !quota.Available ||
		quota.ObservedAt != now.Unix() || quota.Primary == nil || quota.Primary.RemainingPercent != 0 {
		t.Fatalf("usage: %d %s", out.Code, out.Body)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Claude configuration was touched: %v", err)
	}
}
