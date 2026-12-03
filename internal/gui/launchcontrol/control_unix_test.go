//go:build darwin || linux

package launchcontrol

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRejectsSharedControlDirectory(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".active-stack", "gui-launcher")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if lease, err := Acquire(home); err == nil {
		_ = lease.Close()
		t.Fatal("accepted a control directory readable by other users")
	}
}

func TestControlSocketIsPrivate(t *testing.T) {
	lease, err := Acquire(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lease.Close() })
	if err := lease.Serve(7420, func() {}); err != nil {
		t.Fatal(err)
	}
	path, err := socketPath(lease.dir.Name(), false)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSocket == 0 || info.Mode().Perm() != 0600 || !ownedByCaller(info) {
		t.Fatalf("insecure socket mode: %v", info.Mode())
	}
}
