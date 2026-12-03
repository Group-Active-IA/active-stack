package providers

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// The picker used to open behind the browser, because the panel is not the
// foreground process, and the request then waited until it timed out. The
// dialog is now lifted by a helper compiled inside the script. This test
// compiles that helper and exercises its setup and cleanup without opening a window.
func TestWindowsDirectoryDialogLiftsItsOwnDialog(t *testing.T) {
	const marker = "$dialog = [System.Windows.Forms.FolderBrowserDialog]::new()"
	setup, _, found := strings.Cut(windowsDirectoryDialog, marker)
	if !found {
		t.Fatal("dialog script changed shape: marker not found")
	}
	for _, need := range []string{"#32770", "SetWindowPos", "SWP_NOACTIVATE", "Add_Tick", "ShowDialog($owner)", "-1"} {
		if !strings.Contains(windowsDirectoryDialog, need) {
			t.Errorf("dialog script lacks %q: the picker would open behind the browser", need)
		}
	}
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"),
		"-NoLogo", "-NoProfile", "-NonInteractive", "-STA", "-Command", setup+"\n[AS.Native]::BeforeOpening([IntPtr]::Zero); try { [AS.Native]::RaiseDialogs() } finally { [AS.Native]::AfterOpening() }")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the helper does not compile or run: %v\n%s", err, output)
	}
	if got := strings.TrimSpace(string(output)); got != "False" {
		t.Fatalf("with no dialog open RaiseDialogs() = %q, want False", got)
	}
}

func TestWindowsNativeGitAnchorRejectsReparseVolumesOrBlocksRenaming(t *testing.T) {
	base := t.TempDir()
	native := filepath.Join(base, "selected")
	parentPath := filepath.Join(native, "parent")
	path := filepath.Join(parentPath, "target")
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	parent, err := os.OpenRoot(parentPath)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	info, err := parent.Stat("target")
	if err != nil {
		t.Fatal(err)
	}
	volume := windows.StringToUTF16Ptr(filepath.VolumeName(path) + `\`)
	var flags uint32
	if err := windows.GetVolumeInformation(volume, nil, 0, nil, nil, &flags, nil, 0); err != nil {
		t.Fatal(err)
	}
	_, release, err := anchorNativeGit(parent, "target", info)
	if flags&windows.FILE_SUPPORTS_REPARSE_POINTS != 0 {
		if !errors.Is(err, errNativeWriteUnavailable) {
			if release != nil {
				release()
			}
			t.Fatalf("reparse-capable Windows volume not rejected: %v", err)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	for _, path := range []string{native, path} {
		if err := os.Rename(path, path+"-replacement"); err == nil {
			t.Fatalf("anchored directory could be renamed: %s", path)
		}
	}
}
