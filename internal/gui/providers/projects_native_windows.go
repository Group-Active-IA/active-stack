package providers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

const windowsDirectoryDialog = `
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
Add-Type -AssemblyName System.Windows.Forms
$dialog = [System.Windows.Forms.FolderBrowserDialog]::new()
try {
    $dialog.Description = 'Active Stack - Select a project folder'
    $dialog.RootFolder = [Environment+SpecialFolder]::Desktop
    $dialog.ShowNewFolderButton = $false
    if ($dialog.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) {
        ConvertTo-Json -InputObject $dialog.SelectedPath -Compress
    } else {
        'null'
    }
} finally {
    $dialog.Dispose()
}
`

func pickNativeDirectory(ctx context.Context) (string, error) {
	var sessionID uint32
	if err := windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &sessionID); err != nil || sessionID == 0 {
		return "", errNativePickerUnavailable
	}
	dir, err := windows.GetSystemDirectory()
	if err != nil || !filepath.IsAbs(dir) {
		return "", errNativePickerUnavailable
	}
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe"),
		"-NoLogo", "-NoProfile", "-NonInteractive", "-STA", "-Command", windowsDirectoryDialog)
	cmd.Dir = dir
	// Hide the console, not the process's first window (the directory picker).
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	cmd.WaitDelay = time.Second
	var output nativePickerBuffer
	cmd.Stdout = &output
	if err := cmd.Run(); err != nil {
		return "", errNativePickerUnavailable
	}
	var path *string
	if json.Unmarshal(output.buffer.Bytes(), &path) != nil {
		return "", errNativePickerUnavailable
	}
	if path == nil {
		return "", nil
	}
	return *path, nil
}

func physicalDrive(path string) (string, bool) {
	volume := filepath.VolumeName(path)
	if !localDriveLetter(volume) {
		return "", false
	}
	device, err := windows.UTF16PtrFromString(volume)
	if err != nil {
		return "", false
	}
	base := windows.StringToUTF16Ptr(volume + `\`)
	switch windows.GetDriveType(base) {
	case windows.DRIVE_FIXED, windows.DRIVE_REMOVABLE:
	default:
		return "", false
	}
	var target [32768]uint16
	if _, err := windows.QueryDosDevice(device, &target[0], uint32(len(target))); err != nil {
		return "", false
	}
	// SUBST targets use an alias to an existing DOS path. Remote mappings and
	// aliases must not undermine the protected-path check across drive letters.
	physical := windows.UTF16ToString(target[:])
	if !strings.HasPrefix(strings.ToLower(physical), `\device\harddiskvolume`) {
		return "", false
	}
	return physical, true
}

func distinctProjectVolumes(first, second string) bool {
	if strings.EqualFold(filepath.VolumeName(first), filepath.VolumeName(second)) {
		return false
	}
	firstVolume, firstOK := physicalDrive(first)
	secondVolume, secondOK := physicalDrive(second)
	return firstOK && secondOK && !strings.EqualFold(firstVolume, secondVolume)
}

func nativeLocalPath(path string, root *os.Root) bool {
	if _, ok := physicalDrive(path); !ok {
		return false
	}
	folder, err := root.Open(".")
	if err != nil {
		return false
	}
	defer folder.Close()
	// Resolve the identity held open by Root. A canonical DOS drive path must
	// name that same directory through the path that will later be registered.
	return finalNativePath(path, windows.Handle(folder.Fd()))
}

func finalNativePath(path string, folder windows.Handle) bool {
	// NTFS long paths are finite and this buffer also bounds normalization.
	var final [32768]uint16
	n, err := windows.GetFinalPathNameByHandle(folder, &final[0], uint32(len(final)), 0)
	if err != nil || n == 0 || n >= uint32(len(final)) {
		return false
	}
	canonical, ok := strings.CutPrefix(windows.UTF16ToString(final[:n]), `\\?\`)
	return ok && strings.EqualFold(canonical, path)
}

func canAnchorNativeGit(path string) bool {
	if _, ok := physicalDrive(path); !ok {
		return false
	}
	root := windows.StringToUTF16Ptr(filepath.VolumeName(path) + `\`)
	var flags uint32
	if err := windows.GetVolumeInformation(root, nil, 0, nil, nil, &flags, nil, 0); err != nil {
		return false
	}
	// FILE_SHARE_READ blocks rename and handles opened for file-data writes,
	// but not a FILE_WRITE_ATTRIBUTES-only handle. Filesystems advertising
	// reparse points can still redirect a path through such a handle.
	return flags&windows.FILE_SUPPORTS_REPARSE_POINTS == 0
}

func anchorNativeGit(parent *os.Root, name string, expected os.FileInfo) (string, func(), error) {
	parentPath := filepath.Clean(parent.Name())
	if !canAnchorNativeGit(parentPath) {
		return "", nil, errNativeWriteUnavailable
	}
	target := filepath.Join(parentPath, name)
	paths := []string{target}
	for folder := parentPath; filepath.Dir(folder) != folder; folder = filepath.Dir(folder) {
		paths = append(paths, folder)
	}
	slices.Reverse(paths)
	held := make([]*os.File, 0, len(paths))
	closeAll := func() {
		for i := len(held) - 1; i >= 0; i-- {
			_ = held[i].Close()
		}
	}
	// Open from the volume toward the leaf, allowing reads but preventing
	// existing or new write/delete handles on each directory. Keep the
	// handles alive for Git so the cwd path cannot be renamed or turned into
	// a reparse point between validation and CreateProcess.
	for _, path := range paths {
		file, err := holdNativeDirectory(path)
		if err != nil {
			closeAll()
			return "", nil, fmt.Errorf("anchor path component %q: %w", filepath.Base(path), err)
		}
		held = append(held, file)
	}
	leaf := held[len(held)-1]
	info, err := leaf.Stat()
	if err != nil || !os.SameFile(expected, info) {
		closeAll()
		return "", nil, fmt.Errorf("anchor target changed: %w", ErrProjectUnavailable)
	}
	return target, closeAll, nil
}

func holdNativeDirectory(path string) (*os.File, error) {
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, ErrProjectUnavailable
	}
	handle, err := windows.CreateFile(ptr, windows.FILE_LIST_DIRECTORY|windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) || errors.Is(err, windows.ERROR_PATH_NOT_FOUND) {
			return nil, ErrProjectUnavailable
		}
		return nil, errNativeWriteUnavailable
	}
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil ||
		info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 ||
		info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 ||
		!finalNativePath(path, handle) {
		_ = windows.CloseHandle(handle)
		return nil, ErrProjectUnavailable
	}
	return os.NewFile(uintptr(handle), path), nil
}
