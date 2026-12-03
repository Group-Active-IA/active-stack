//go:build windows

package launchproc

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
)

var getConsoleWindow = syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleWindow")

// TestDetachDoesNotCascadeToGrandchildren proves that a process spawned via
// detach() leaves its own descendants free to allocate a visible console the
// same way the original worker would have. git, agent-detection probes and
// any other console app the panel shells out to inherit whatever "has no
// console" state detach() leaves behind; a flag that only hides the direct
// child (as DETACHED_PROCESS does) still lets every further-removed
// grandchild flash its own window.
func TestDetachDoesNotCascadeToGrandchildren(t *testing.T) {
	out := filepath.Join(t.TempDir(), "hwnd.txt")
	mid := exec.Command(os.Args[0], "-test.run=^TestConsoleCascadeMid$")
	mid.Env = append(os.Environ(), "ACTIVE_STACK_TEST_CASCADE=1", "ACTIVE_STACK_TEST_CASCADE_OUT="+out)
	if err := detach(mid); err != nil {
		t.Fatal(err)
	}
	if err := mid.Run(); err != nil {
		t.Fatal(err)
	}
	reported, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	hwnd, err := strconv.ParseUint(string(reported), 10, 64)
	if err != nil {
		t.Fatalf("grandchild reported %q: %v", reported, err)
	}
	if hwnd != 0 {
		t.Fatalf("grandchild allocated its own console window (hwnd=%d); detach() must leave children unable to cascade a visible console", hwnd)
	}
}

// TestConsoleCascadeMid is not a real test: it is the "mid" generation of the
// cascade, re-exec'd by TestDetachDoesNotCascadeToGrandchildren. It spawns a
// further child with no special creation flags, exactly as the panel's own
// exec.Command call sites (git, agent probes, drivers) do today.
func TestConsoleCascadeMid(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_TEST_CASCADE") != "1" {
		t.Skip("only runs as a re-exec'd helper")
	}
	leaf := exec.Command(os.Args[0], "-test.run=^TestConsoleCascadeLeaf$")
	leaf.Env = append(os.Environ(), "ACTIVE_STACK_TEST_CASCADE_LEAF=1")
	if err := leaf.Run(); err != nil {
		t.Fatal(err)
	}
}

// TestConsoleCascadeLeaf is not a real test: it is the "grandchild" generation
// of the cascade. It reports whether Windows allocated it a visible console.
func TestConsoleCascadeLeaf(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_TEST_CASCADE_LEAF") != "1" {
		t.Skip("only runs as a re-exec'd helper")
	}
	hwnd, _, _ := getConsoleWindow.Call()
	out := os.Getenv("ACTIVE_STACK_TEST_CASCADE_OUT")
	if err := os.WriteFile(out, []byte(strconv.FormatUint(uint64(hwnd), 10)), 0o600); err != nil {
		t.Fatal(err)
	}
}
