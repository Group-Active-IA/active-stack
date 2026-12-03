package session

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

const (
	claudeAgentID          = "claude"
	claudeQuotaCommand     = "gui-claude-quota"
	claudeQuotaDirPrefix   = "active-stack-claude-quota-"
	claudeQuotaInputLimit  = 64 << 10
	claudeQuotaOutputLimit = 1024
	claudeQuotaTTL         = 15 * time.Minute
	quotaPermit            = "consent"
	quotaWriterLock        = "writer.lock"
	quotaSnapshot          = "snapshot.json"
	quotaPending           = "snapshot.pending"
)

type claudeQuotaSample struct {
	drivers.Quota
	ObservedAt int64 `json:"observedAt"`
}

type nativeClaudeQuotaWindow struct {
	UsedPercentage *float64 `json:"used_percentage"`
	ResetsAt       *int64   `json:"resets_at"`
}

func decodeClaudeQuota(input io.Reader, now time.Time) (claudeQuotaSample, error) {
	var raw struct {
		RateLimits struct {
			FiveHour *nativeClaudeQuotaWindow `json:"five_hour"`
			SevenDay *nativeClaudeQuotaWindow `json:"seven_day"`
		} `json:"rate_limits"`
	}
	if err := readBoundedQuotaJSON(input, claudeQuotaInputLimit, &raw); err != nil {
		return claudeQuotaSample{}, err
	}
	return claudeQuotaSample{
		Quota: drivers.Quota{
			Primary:   normalizeClaudeWindow(raw.RateLimits.FiveHour, 5*60),
			Secondary: normalizeClaudeWindow(raw.RateLimits.SevenDay, 7*24*60),
		},
		ObservedAt: now.UnixNano(),
	}, nil
}

func readBoundedQuotaJSON(input io.Reader, limit int64, output any) error {
	data, err := io.ReadAll(io.LimitReader(input, limit+1))
	if err != nil || int64(len(data)) > limit || json.Unmarshal(data, output) != nil {
		return ErrInvalid
	}
	return nil
}

func normalizeClaudeWindow(w *nativeClaudeQuotaWindow, minutes int64) *drivers.QuotaWindow {
	if w == nil || w.UsedPercentage == nil || *w.UsedPercentage < 0 || *w.UsedPercentage > 100 {
		return nil
	}
	result := &drivers.QuotaWindow{RemainingPercent: 100 - *w.UsedPercentage, WindowDurationMins: &minutes}
	if w.ResetsAt != nil && *w.ResetsAt > 0 && *w.ResetsAt <= 253402300799 {
		result.ResetsAt = w.ResetsAt
	}
	return result
}

type claudeQuotaStore struct {
	mu     sync.Mutex
	home   string
	run    string
	exe    string
	parent *os.Root
	root   *os.Root
	slots  map[string]*os.Root
	latest claudeQuotaSample
}

func usableClaudeQuotaExecutable(exe string) string {
	exe, err := filepath.EvalSymlinks(exe)
	if err != nil || !filepath.IsAbs(exe) {
		return ""
	}
	info, err := os.Stat(exe)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	if _, err := quotaStatusLineCommand(exe, "", ""); err != nil {
		return ""
	}
	return exe
}

func (m *Manager) claudeQuotaProgram() (Program, bool) {
	p, ok := m.programs[claudeAgentID]
	if !ok || m.claudeQuotaExe == "" || !terminalSupported() {
		return Program{}, false
	}
	_, err := exec.LookPath(p.Bin)
	return p, err == nil
}

// startClaudeQuotaCapture is called with the manager locked.
func (m *Manager) startClaudeQuotaCapture() (string, func(), error) {
	if m.claudeQuota == nil {
		store, err := newClaudeQuotaStore(m.claudeQuotaHome, m.claudeQuotaExe)
		if err != nil {
			return "", nil, err
		}
		m.claudeQuota = store
	}
	store := m.claudeQuota
	settings, token, err := store.open()
	if err != nil {
		return "", nil, err
	}
	return settings, func() { store.revoke(token) }, nil
}

func newClaudeQuotaStore(home, exe string) (*claudeQuotaStore, error) {
	if !filepath.IsAbs(exe) {
		return nil, ErrUnavailable
	}
	parent, err := openClaudeQuotaParent(home, true)
	if err != nil {
		return nil, err
	}
	run, err := quotaToken()
	if err != nil {
		parent.Close()
		return nil, err
	}
	runDir := claudeQuotaDirPrefix + run
	if err := mkdirPrivateQuotaRun(parent, runDir); err != nil {
		parent.Close()
		return nil, err
	}
	root, err := openQuotaDirectory(parent, runDir)
	if err != nil {
		_ = parent.Remove(runDir)
		parent.Close()
		return nil, err
	}
	return &claudeQuotaStore{home: home, run: run, exe: exe, parent: parent, root: root, slots: make(map[string]*os.Root)}, nil
}

// Store observations in an Active Stack state directory which the project
// registry excludes from registered roots. Temp may itself be a project.
func openClaudeQuotaParent(home string, create bool) (*os.Root, error) {
	canonical, err := filepath.EvalSymlinks(home)
	if err != nil || !filepath.IsAbs(canonical) {
		return nil, ErrUnavailable
	}
	parent, err := os.OpenRoot(canonical)
	if err != nil {
		return nil, err
	}
	for _, name := range []string{".active-stack", "gui"} {
		if create {
			if err := parent.Mkdir(name, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
				parent.Close()
				return nil, err
			}
		}
		next, err := openQuotaDirectory(parent, name)
		parent.Close()
		if err != nil {
			return nil, err
		}
		parent = next
	}
	return parent, nil
}

func quotaToken() (string, error) {
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(token[:]), nil
}

func validQuotaToken(token string) bool {
	if len(token) != 32 {
		return false
	}
	data, err := hex.DecodeString(token)
	return err == nil && hex.EncodeToString(data) == token
}

func openQuotaDirectory(parent *os.Root, name string) (*os.Root, error) {
	before, err := parent.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !before.IsDir() {
		return nil, ErrInvalid
	}
	dir, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	info, err := dir.Stat(".")
	after, currentErr := parent.Lstat(name)
	if err != nil || currentErr != nil || !after.IsDir() || !os.SameFile(before, info) || !os.SameFile(after, info) {
		dir.Close()
		return nil, ErrInvalid
	}
	return dir, nil
}

func (c *claudeQuotaStore) open() (settings, token string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.root == nil {
		return "", "", ErrUnavailable
	}
	token, err = quotaToken()
	if err != nil {
		return "", "", err
	}
	command, err := quotaStatusLineCommand(c.exe, c.run, token)
	if err != nil {
		return "", "", err
	}
	payload, err := json.Marshal(map[string]any{"statusLine": map[string]string{"type": "command", "command": command}})
	if err != nil {
		return "", "", err
	}
	if err = c.root.Mkdir(token, 0o700); err != nil {
		return "", "", err
	}
	slot, err := openQuotaDirectory(c.root, token)
	if err != nil {
		_ = c.root.Remove(token)
		return "", "", err
	}
	for _, name := range []string{quotaPermit, quotaWriterLock} {
		f, createErr := slot.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if createErr == nil {
			createErr = f.Close()
		}
		if createErr != nil {
			slot.Close()
			_ = c.root.RemoveAll(token)
			return "", "", createErr
		}
	}
	c.slots[token] = slot
	return string(payload), token, nil
}

// CollectClaudeQuota reads only the standard input provided by Claude Code. The
// helper has no command/configuration inputs or caller-selected destination.
func CollectClaudeQuota(args []string, input io.Reader) error {
	if len(args) != 2 {
		return ErrInvalid
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ErrUnavailable
	}
	return collectClaudeQuota(home, args[0], args[1], input, time.Now())
}

func collectClaudeQuota(home, run, token string, input io.Reader, now time.Time) error {
	if !validQuotaToken(run) || !validQuotaToken(token) {
		return ErrInvalid
	}
	parent, err := openClaudeQuotaParent(home, false)
	if err != nil {
		return err
	}
	defer parent.Close()
	dir, err := openQuotaDirectory(parent, claudeQuotaDirPrefix+run)
	if err != nil {
		return err
	}
	defer dir.Close()
	slot, err := openQuotaDirectory(dir, token)
	if err != nil {
		return err
	}
	defer slot.Close()
	permit, err := slot.Lstat(quotaPermit)
	if err != nil || !permit.Mode().IsRegular() {
		return ErrUnavailable
	}
	sample, err := decodeClaudeQuota(input, now)
	if err != nil || sample.Primary == nil && sample.Secondary == nil {
		return err
	}
	return publishClaudeQuota(slot, permit, sample)
}

func publishClaudeQuota(slot *os.Root, permit os.FileInfo, sample claudeQuotaSample) error {
	lock, err := openQuotaRegularFile(slot, quotaWriterLock, os.O_RDWR)
	if err != nil {
		return err
	}
	defer lock.Close()
	if !tryClaudeQuotaWriteLock(lock) {
		// A concurrent update is expendable. Claude invokes the status line
		// again on the next response. Closing the file releases the lock.
		return nil
	}
	// A previous collector may have been killed mid-write. Its lock has been
	// released by the OS, so a new invocation can reclaim the staging name.
	if err := slot.Remove(quotaPending); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	out, err := slot.OpenFile(quotaPending, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	removePending := true
	defer func() {
		if removePending {
			_ = slot.Remove(quotaPending)
		}
	}()
	err = json.NewEncoder(out).Encode(sample)
	if err := errors.Join(err, out.Close()); err != nil {
		return err
	}
	current, err := slot.Lstat(quotaPermit)
	if err != nil || !current.Mode().IsRegular() || !os.SameFile(permit, current) {
		return ErrUnavailable
	}
	// Concurrent invocations may finish reading out of order. Do not replace
	// a more recent observation with an older one.
	if existing := loadClaudeQuota(slot); existing.ObservedAt >= sample.ObservedAt {
		return nil
	}
	if err := slot.Rename(quotaPending, quotaSnapshot); err != nil {
		return err
	}
	removePending = false
	return nil
}

func loadClaudeQuota(dir *os.Root) claudeQuotaSample {
	f, err := openQuotaRegularFile(dir, quotaSnapshot, os.O_RDONLY)
	if err != nil {
		return claudeQuotaSample{}
	}
	defer f.Close()
	var sample claudeQuotaSample
	if err := readBoundedQuotaJSON(f, claudeQuotaOutputLimit, &sample); err != nil {
		return claudeQuotaSample{}
	}
	return sample
}

func openQuotaRegularFile(dir *os.Root, name string, flags int) (*os.File, error) {
	info, err := dir.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > claudeQuotaOutputLimit {
		return nil, ErrUnavailable
	}
	f, err := dir.OpenFile(name, flags, 0)
	if err != nil {
		return nil, err
	}
	actual, err := f.Stat()
	if err != nil || !actual.Mode().IsRegular() || !os.SameFile(info, actual) {
		f.Close()
		return nil, ErrUnavailable
	}
	return f, nil
}

func (c *claudeQuotaStore) revoke(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	slot := c.slots[token]
	if slot == nil {
		return
	}
	delete(c.slots, token)
	_ = slot.Remove(quotaPermit)
	if sample := loadClaudeQuota(slot); sample.ObservedAt > c.latest.ObservedAt {
		c.latest = sample
	}
	_ = slot.Close()
	_ = c.root.RemoveAll(token)
}

func (c *claudeQuotaStore) close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.root == nil {
		return
	}
	for _, slot := range c.slots {
		_ = slot.Remove(quotaPermit)
		_ = slot.Close()
	}
	clear(c.slots)
	_ = c.root.Close()
	c.root = nil
	_ = c.parent.RemoveAll(claudeQuotaDirPrefix + c.run)
	_ = c.parent.Close()
	c.latest = claudeQuotaSample{}
}

func (c *claudeQuotaStore) read(now time.Time) quotaResponse {
	c.mu.Lock()
	defer c.mu.Unlock()
	latest := c.latest
	for _, slot := range c.slots {
		if sample := loadClaudeQuota(slot); sample.ObservedAt > latest.ObservedAt {
			latest = sample
		}
	}
	if latest.ObservedAt <= 0 || latest.ObservedAt > now.Add(time.Second).UnixNano() {
		return quotaResponse{Reason: "quota_unobserved"}
	}
	result := quotaResponse{ObservedAt: time.Unix(0, latest.ObservedAt).Unix()}
	if now.Sub(time.Unix(0, latest.ObservedAt)) < claudeQuotaTTL {
		result.Primary = freshClaudeWindow(latest.Primary, now, 5*60)
		result.Secondary = freshClaudeWindow(latest.Secondary, now, 7*24*60)
	}
	result.Available = result.Primary != nil || result.Secondary != nil
	if !result.Available {
		result.Reason = "quota_stale"
	}
	return result
}

func freshClaudeWindow(w *drivers.QuotaWindow, now time.Time, minutes int64) *drivers.QuotaWindow {
	if w == nil || w.WindowDurationMins == nil || *w.WindowDurationMins != minutes ||
		w.RemainingPercent < 0 || w.RemainingPercent > 100 ||
		(w.ResetsAt != nil && (*w.ResetsAt <= now.Unix() || *w.ResetsAt > 253402300799)) {
		return nil
	}
	return w
}
