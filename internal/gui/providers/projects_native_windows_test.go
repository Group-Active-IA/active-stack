package providers

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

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
