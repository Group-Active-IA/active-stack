package session

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

type chatStartDriver func(context.Context, drivers.SessionSpec) (drivers.Session, error)

func (chatStartDriver) Agent() model.Agent { return model.AgentOpenCode }
func (chatStartDriver) Capabilities() drivers.Capabilities {
	return drivers.Capabilities{Chat: true}
}
func (d chatStartDriver) Start(ctx context.Context, spec drivers.SessionSpec) (drivers.Session, error) {
	return d(ctx, spec)
}

type chatStartProjects map[string]string

func (r chatStartProjects) OpenProject(id string) (*os.Root, error) {
	return os.OpenRoot(r[id])
}

func waitChatStart[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case result := <-ch:
		return result
	case <-time.After(3 * time.Second):
		t.Fatal("chat startup operation did not finish")
		var zero T
		return zero
	}
}

func TestPendingChatReservesDirectoryAndCapacityWithoutBlockingTerminals(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	projects := chatStartProjects{"chat": t.TempDir(), "other": t.TempDir()}
	m := NewManager(projects, []Program{{ID: "fixture", Name: "Fixture", Bin: exe}})
	t.Cleanup(m.Close)
	m.startProcess = func(string, []string, string, uint16, uint16) (process, error) {
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	entered := make(chan struct{}, 1)
	m.AddDriver(chatStartDriver(func(ctx context.Context, _ drivers.SessionSpec) (drivers.Session, error) {
		entered <- struct{}{}
		<-ctx.Done()
		return nil, ctx.Err()
	}))
	request, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan error, 1)
	go func() {
		_, err := m.startChat(request, "chat", "opencode", DirectoryCurrent, false)
		started <- err
	}()
	waitChatStart(t, entered)

	terminals := make(chan error, 1)
	go func() {
		if _, err := m.Start("chat", "fixture", "SDD"); !errors.Is(err, ErrSharedDirectory) {
			terminals <- errors.New("pending chat did not reserve its directory")
			return
		}
		for range maxSessions - 1 {
			if _, err := m.StartIn("other", "fixture", "SDD", DirectoryCurrent, true); err != nil {
				terminals <- err
				return
			}
		}
		if _, err := m.StartIn("other", "fixture", "SDD", DirectoryCurrent, true); !errors.Is(err, ErrBusy) {
			terminals <- errors.New("pending chat did not reserve its capacity")
			return
		}
		terminals <- nil
	}()
	if err := waitChatStart(t, terminals); err != nil {
		t.Fatal(err)
	}

	cancel()
	if err := waitChatStart(t, started); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("cancelled chat start: %v", err)
	}
	if _, err := m.Start("chat", "fixture", "SDD"); err != nil {
		t.Fatalf("cancelled start did not release capacity and directory: %v", err)
	}
}

func TestPublishedChatOutlivesRequestAndCloseCancelsPendingStart(t *testing.T) {
	m := NewManager(chatStartProjects{"ready": t.TempDir(), "pending": t.TempDir()}, nil)
	t.Cleanup(m.Close)
	ready := &approvalFixture{events: make(chan drivers.Event)}
	life := make(chan context.Context, 1)
	m.AddDriver(chatStartDriver(func(ctx context.Context, _ drivers.SessionSpec) (drivers.Session, error) {
		life <- ctx
		return ready, nil
	}))
	request, cancel := context.WithCancel(context.Background())
	defer cancel()
	c, err := m.startChat(request, "ready", "opencode", DirectoryCurrent, false)
	if err != nil {
		t.Fatal(err)
	}
	current := waitChatStart(t, life)
	cancel()
	if err := current.Err(); err != nil {
		t.Fatalf("published chat inherited HTTP cancellation: %v", err)
	}

	entered := make(chan struct{})
	m.AddDriver(chatStartDriver(func(ctx context.Context, _ drivers.SessionSpec) (drivers.Session, error) {
		close(entered)
		<-ctx.Done()
		return nil, ctx.Err()
	}))
	started := make(chan error, 1)
	go func() {
		_, err := m.startChat(context.Background(), "pending", "opencode", DirectoryCurrent, false)
		started <- err
	}()
	waitChatStart(t, entered)
	closed := make(chan struct{})
	go func() { m.Close(); close(closed) }()
	waitChatStart(t, closed)
	if err := waitChatStart(t, started); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("start should be cancelled by Close: %v", err)
	}
	waitChatStart(t, c.done)
	waitChatStart(t, current.Done())
}
