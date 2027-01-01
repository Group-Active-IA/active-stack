package session

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type changeFixture struct {
	*Manager
	project string
	first   Session
	starts  int
	fail    bool
}

// newChangeFixture opens one Claude terminal with a saved conversation, plus
// other terminals that share its folder.
func newChangeFixture(t *testing.T, others int) *changeFixture {
	t.Helper()
	f := &changeFixture{project: strings.Repeat("a", 32)}
	bin, _ := os.Executable()
	f.Manager = NewManager(registeredHistory{t.TempDir(), f.project}, []Program{
		{ID: "claude", Name: "Claude", Bin: bin}, {ID: "shell", Name: "Shell", Bin: bin},
	}, NewContentStore(t.TempDir()))
	t.Cleanup(f.Close)
	f.startProcess = func(string, []string, string, uint16, uint16) (process, error) {
		if f.fail {
			return nil, errors.New("launch failed")
		}
		f.starts++
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	f.hasConversation = func(string) bool { return true }
	var err error
	if f.first, err = f.Start(f.project, "claude", ""); err != nil {
		t.Fatal(err)
	}
	for range others {
		if _, err := f.StartIn(f.project, "shell", "", DirectoryCurrent, true); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *changeFixture) change() (Session, error) {
	return f.Resume(f.project, f.first.ID, Size{}, drivers.ModelSelection{Model: "sonnet"})
}

func (f *changeFixture) running(id string) bool {
	return slices.ContainsFunc(f.List(f.project), func(s Session) bool { return s.ID == id && s.Running })
}

func TestModelChangeReplacesATabThatSharesItsFolderOrFillsTheLimit(t *testing.T) {
	for name, others := range map[string]int{"shared folder": 1, "session limit": maxSessions - 1} {
		t.Run(name, func(t *testing.T) {
			f := newChangeFixture(t, others)
			started, err := f.change()
			if err != nil || started.Model != "sonnet" || started.AgentSessionID != f.first.AgentSessionID {
				t.Fatalf("change = %+v, %v", started, err)
			}
			if f.running(f.first.ID) || !f.running(started.ID) || len(f.sessions) != others+1 {
				t.Fatalf("tabs after the change: %+v", f.List(f.project))
			}
		})
	}
}

func TestModelChangeThatCannotRelaunchKeepsTheOpenTab(t *testing.T) {
	for name, breakIt := range map[string]func(*changeFixture){
		"program missing": func(f *changeFixture) {
			program := f.programs["claude"]
			program.Bin = "active-stack-no-such-program"
			f.programs["claude"] = program
		},
		"worktree missing": func(f *changeFixture) {
			s := f.get(f.first.ID)
			s.mu.Lock()
			defer s.mu.Unlock()
			s.info.Isolated, s.info.WorktreeID = true, s.info.ID
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newChangeFixture(t, 0)
			breakIt(f)
			if _, err := f.change(); !errors.Is(err, ErrUnavailable) {
				t.Fatalf("err = %v", err)
			}
			if !f.running(f.first.ID) {
				t.Fatal("a change that could not work closed the tab")
			}
		})
	}
}

func TestModelChangeSaysWhenTheTabWasLeftClosed(t *testing.T) {
	f := newChangeFixture(t, 0)
	f.fail = true
	_, err := f.change()
	if !errors.Is(err, ErrTerminalClosed) || f.running(f.first.ID) {
		t.Fatalf("err = %v, tabs %+v", err, f.List(f.project))
	}
	reply := httptest.NewRecorder()
	writeReply(reply, nil, err)
	if reply.Code != http.StatusServiceUnavailable || !strings.Contains(reply.Body.String(), `"terminal_closed"`) {
		t.Fatalf("reply = %d %s", reply.Code, reply.Body)
	}
	// The conversation is still there: the stopped tab can be resumed.
	f.fail = false
	if _, err := f.Resume(f.project, f.first.ID, Size{}, drivers.ModelSelection{}); err != nil {
		t.Fatalf("resume after a failed change: %v", err)
	}
}

func TestStoppedTabStillAsksForAFreeFolder(t *testing.T) {
	f := newChangeFixture(t, 1)
	if err := f.Stop(f.first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Resume(f.project, f.first.ID, Size{}, drivers.ModelSelection{}); !errors.Is(err, ErrSharedDirectory) {
		t.Fatalf("resume = %v", err)
	}
	if _, err := f.change(); !errors.Is(err, ErrSharedDirectory) {
		t.Fatalf("resume with a change = %v", err)
	}
}

// Two changes at once must not open the same conversation twice.
func TestConcurrentModelChangesOpenOneProcess(t *testing.T) {
	f := newChangeFixture(t, 1)
	results := make(chan error, 2)
	for range 2 {
		go func() { _, err := f.change(); results <- err }()
	}
	failed := 0
	for range 2 {
		if <-results != nil {
			failed++
		}
	}
	if failed != 1 || f.starts != 3 {
		t.Fatalf("failed = %d, processes started = %d", failed, f.starts)
	}
}
