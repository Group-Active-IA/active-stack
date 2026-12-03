package launchcontrol

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestAcquireSerializesProfile(t *testing.T) {
	home := t.TempDir()
	const attempts = 6
	results := make(chan error, attempts)
	leases := make(chan *Lease, attempts)
	var start sync.WaitGroup
	start.Add(1)
	for range attempts {
		go func() {
			start.Wait()
			lease, err := Acquire(home)
			if err == nil {
				leases <- lease
			}
			results <- err
		}()
	}
	start.Done()
	for range attempts {
		switch err := <-results; {
		case err == nil, errors.Is(err, ErrRunning):
		default:
			t.Errorf("Acquire: %v", err)
		}
	}
	close(leases)
	if len(leases) != 1 {
		t.Errorf("got %d leases, want exactly one", len(leases))
	}
	for lease := range leases {
		if err := lease.Close(); err != nil {
			t.Error(err)
		}
	}
	next, err := Acquire(home)
	if err != nil {
		t.Fatalf("Acquire after release: %v", err)
	}
	t.Cleanup(func() { _ = next.Close() })
}

func TestInspectAndStopWaitForRelease(t *testing.T) {
	home := t.TempDir()
	lease, err := Acquire(home)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lease.Close() })
	before, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := Inspect(before, home); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("unpublished lease: %v", err)
	}
	requested := make(chan struct{}, 1)
	if err := lease.Serve(7420, func() { requested <- struct{}{} }); err != nil {
		t.Fatal(err)
	}
	want := Info{PID: os.Getpid(), Port: 7420}
	if info, err := Inspect(before, home); info != want || err != nil {
		t.Fatalf("Inspect = %+v, %v", info, err)
	}
	result := make(chan error, 1)
	go func() {
		info, err := Stop(before, home)
		if info != want {
			t.Errorf("Stop info = %+v, want %+v", info, want)
		}
		result <- err
	}()
	select {
	case <-requested:
	case <-before.Done():
		t.Fatal("no cooperative stop request")
	}
	select {
	case err := <-result:
		t.Fatalf("Stop returned before release: %v", err)
	default:
	}
	if err := lease.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	if _, err := Inspect(before, home); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("Inspect after release: %v", err)
	}
}

func TestStopRejectsMismatchedState(t *testing.T) {
	home := t.TempDir()
	lease, err := Acquire(home)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lease.Close() })
	requested := make(chan struct{}, 1)
	if err := lease.Serve(7420, func() { requested <- struct{}{} }); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".active-stack", "gui-launcher", "state.json")
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var record map[string]any
	if err := json.Unmarshal(original, &record); err != nil {
		t.Fatal(err)
	}
	record["pid"] = os.Getpid() + 1
	stale, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, stale, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := Stop(ctx, home); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("Stop with mismatched identity: %v", err)
	}
	select {
	case <-requested:
		t.Fatal("mismatched state reached the stop callback")
	default:
	}
}

func TestStaleStateWithoutListenerCanBeReplaced(t *testing.T) {
	home := t.TempDir()
	lease, err := Acquire(home)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lease.Close() })
	stale := record{
		Info:      Info{PID: os.Getpid(), Port: 7420},
		StartedAt: time.Now().UTC().Format(time.RFC3339Nano),
		Instance:  "00112233445566778899aabbccddeeff",
	}
	if err := publishRecord(lease.dir, stale); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := Stop(ctx, home); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("Stop without endpoint: %v", err)
	}
	if err := lease.Serve(7421, func() {}); err != nil {
		t.Fatalf("replace stale metadata: %v", err)
	}
	info, err := Inspect(ctx, home)
	if err != nil || info.Port != 7421 {
		t.Fatalf("Inspect = %+v, %v", info, err)
	}
}

func TestCloseFromStopCallback(t *testing.T) {
	home := t.TempDir()
	lease, err := Acquire(home)
	if err != nil {
		t.Fatal(err)
	}
	if err := lease.Serve(7420, func() { _ = lease.Close() }); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := Stop(ctx, home); err != nil {
		t.Fatalf("close from callback: %v", err)
	}
}
