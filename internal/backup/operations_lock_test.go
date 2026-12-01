//go:build windows || darwin || linux || freebsd || netbsd || openbsd || dragonfly || illumos || solaris

package backup

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBackupOperationLockChild(t *testing.T) {
	mode := os.Getenv("ACTIVE_STACK_BACKUP_LOCK_TEST_MODE")
	if mode == "" {
		return
	}
	home := os.Getenv("ACTIVE_STACK_BACKUP_LOCK_TEST_HOME")
	o := NewOperations(home)
	switch mode {
	case "hold":
		release, err := o.lockOperations(true)
		if err != nil {
			t.Fatal(err)
		}
		defer release()
		fmt.Println("ready")
		_, _ = io.Copy(io.Discard, os.Stdin)
	case "create":
		fmt.Println("ready")
		if _, err := o.Create([]string{filepath.Join(home, "config.json")}, "subprocess fixture"); err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatalf("unknown fixture mode %q", mode)
	}
}

func TestBackupOperationsSerializeProcessesAndReleaseAfterCrash(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	start := func(mode string) (*exec.Cmd, <-chan error) {
		t.Helper()
		cmd := exec.Command(exe, "-test.run=^TestBackupOperationLockChild$")
		cmd.Env = append(os.Environ(), "ACTIVE_STACK_BACKUP_LOCK_TEST_MODE="+mode, "ACTIVE_STACK_BACKUP_LOCK_TEST_HOME="+home)
		// Keep the holder's stdin open until the process is killed.
		in, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		finished := make(chan struct{})
		ready := make(chan string, 1)
		go func() {
			reader := bufio.NewReader(out)
			line, _ := reader.ReadString('\n')
			ready <- strings.TrimSpace(line)
			_, _ = io.Copy(io.Discard, reader)
			done <- cmd.Wait()
			close(finished)
		}()
		t.Cleanup(func() {
			_ = cmd.Process.Kill()
			_ = in.Close()
			<-finished
		})
		select {
		case line := <-ready:
			if line != "ready" {
				t.Fatalf("%s fixture not ready: %q", mode, line)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("%s fixture timed out", mode)
		}
		return cmd, done
	}
	holder, held := start("hold")
	_, created := start("create")
	select {
	case err := <-created:
		t.Fatalf("backup completed while another process held the lock: %v", err)
	case <-time.After(250 * time.Millisecond):
	}
	if err := holder.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-held
	select {
	case err := <-created:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("backup still waiting after lock holder exited")
	}
	backups, err := NewOperations(home).List()
	if err != nil || len(backups) != 1 || backups[0].Description != "subprocess fixture" {
		t.Fatalf("backups = %+v, %v", backups, err)
	}
}

func TestBackupReadDoesNotCreateLock(t *testing.T) {
	o := NewOperations(t.TempDir())
	if _, err := o.List(); err != nil {
		t.Fatal(err)
	}
	if _, err := o.History(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(o.root()); !os.IsNotExist(err) {
		t.Fatalf("read created the backup root: %v", err)
	}
}
