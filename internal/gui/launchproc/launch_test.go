package launchproc

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestWorkerReapReportsAnUnconfirmedExit(t *testing.T) {
	waiting := make(chan struct{})
	err := reapWorker(func() error { return errors.New("cannot terminate worker") }, waiting, time.Millisecond)
	if !errors.Is(err, ErrWorkerUnreaped) {
		t.Fatalf("reap returned %v", err)
	}
}

func TestStartReturnsAfterReady(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	message, err := start(exe, []string{"-test.run=^TestLaunchHelper$", "--", "ready"}, 4*time.Second)
	if err != nil || string(message) != `{"status":"started"}` {
		t.Fatalf("message %q, error %v", message, err)
	}
}

func TestStartRejectsMissingReadyMessage(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"exit", "timeout"} {
		if _, err := start(exe, []string{"-test.run=^TestLaunchHelper$", "--", mode}, 250*time.Millisecond); err == nil {
			t.Errorf("%s: expected startup failure", mode)
		}
	}
}

func TestLaunchHelper(t *testing.T) {
	if len(os.Args) < 4 || os.Args[2] != "--" {
		return
	}
	switch os.Args[3] {
	case "ready":
		fmt.Println(`{"status":"started"}`)
		time.Sleep(750 * time.Millisecond)
	case "timeout":
		time.Sleep(3 * time.Second)
	}
	os.Exit(0)
}
