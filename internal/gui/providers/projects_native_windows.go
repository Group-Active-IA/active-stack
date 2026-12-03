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

// The panel runs in the background while the browser holds the foreground.
// Windows then opens an owner-less picker behind the browser, where nobody sees
// it and the request waits until it times out. The picker gets an invisible
// owner for centring, and a timer lifts the dialog above the other windows
// once it exists. No input is synthesised and no focus is taken by force.
const windowsDirectoryDialog = `
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
Add-Type -Namespace AS -Name Native -MemberDefinition @'
public delegate bool EnumProc(IntPtr h, IntPtr l);
[DllImport("user32.dll")] public static extern bool EnumThreadWindows(uint t, EnumProc p, IntPtr l);
[DllImport("user32.dll")] public static extern int GetClassName(IntPtr h, System.Text.StringBuilder s, int n);
[DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr h, IntPtr a, int x, int y, int cx, int cy, uint f);
[DllImport("kernel32.dll")] public static extern uint GetCurrentThreadId();
private delegate IntPtr HookProc(int code, IntPtr wParam, IntPtr lParam);
[DllImport("user32.dll")] private static extern IntPtr SetWindowsHookEx(int id, HookProc proc, IntPtr module, uint thread);
[DllImport("user32.dll")] private static extern IntPtr CallNextHookEx(IntPtr hook, int code, IntPtr wParam, IntPtr lParam);
[DllImport("user32.dll")] private static extern bool UnhookWindowsHookEx(IntPtr hook);
[DllImport("user32.dll")] private static extern IntPtr GetWindow(IntPtr window, uint command);
private static readonly HookProc OpeningHook = HandleOpeningActivation;
private static IntPtr openingHook;
private static IntPtr pickerOwner;

public static void BeforeOpening(IntPtr owner) {
  const int WH_CBT = 5;
  pickerOwner = owner;
  openingHook = SetWindowsHookEx(WH_CBT, OpeningHook, IntPtr.Zero, GetCurrentThreadId());
}

public static void AfterOpening() {
  if (openingHook == IntPtr.Zero) return;
  if (UnhookWindowsHookEx(openingHook)) openingHook = IntPtr.Zero;
}

private static IntPtr HandleOpeningActivation(int code, IntPtr window, IntPtr activation) {
  const int HCBT_ACTIVATE = 5;
  // CBTACTIVATESTRUCT begins with the Win32 BOOL fMouse.
  if (code == HCBT_ACTIVATE && IsPickerDialog(window) && Marshal.ReadInt32(activation) == 0) {
    return (IntPtr)1;
  }
  return CallNextHookEx(openingHook, code, window, activation);
}

private static bool IsPickerDialog(IntPtr window) {
  const uint GW_OWNER = 4;
  if (pickerOwner == IntPtr.Zero || GetWindow(window, GW_OWNER) != pickerOwner) return false;
  var name = new System.Text.StringBuilder(64);
  GetClassName(window, name, name.Capacity);
  return name.ToString() == "#32770";
}

public static bool RaiseDialogs() {
  bool found = false;
  EnumThreadWindows(GetCurrentThreadId(), (h, l) => {
    if (IsPickerDialog(h)) {
      const int HWND_TOPMOST = -1;
      const uint SWP_NOSIZE = 0x0001;
      const uint SWP_NOMOVE = 0x0002;
      const uint SWP_NOACTIVATE = 0x0010;
      const uint SWP_SHOWWINDOW = 0x0040;
      found = SetWindowPos(h, (IntPtr)HWND_TOPMOST, 0, 0, 0, 0,
        SWP_NOSIZE | SWP_NOMOVE | SWP_NOACTIVATE | SWP_SHOWWINDOW);
    }
    return !found;
  }, IntPtr.Zero);
  return found;
}
'@
$dialog = [System.Windows.Forms.FolderBrowserDialog]::new()
$owner = [System.Windows.Forms.Form]::new()
$timer = [System.Windows.Forms.Timer]::new()
try {
    $owner.FormBorderStyle = [System.Windows.Forms.FormBorderStyle]::None
    $owner.ShowInTaskbar = $false
    $owner.Opacity = 0
    $owner.StartPosition = [System.Windows.Forms.FormStartPosition]::CenterScreen
    $owner.Size = [System.Drawing.Size]::new(1, 1)
    # Create the owner handle without showing or activating the form.
    $null = $owner.Handle
    $timer.Interval = 100
    $timer.Add_Tick({ if ([AS.Native]::RaiseDialogs()) { [AS.Native]::AfterOpening(); $timer.Stop() } })
    # Prevent the shell from activating its modal window while opening it.
    [AS.Native]::BeforeOpening($owner.Handle)
    $timer.Start()
    $dialog.Description = 'Active Stack - Select a project folder'
    $dialog.RootFolder = [Environment+SpecialFolder]::Desktop
    $dialog.ShowNewFolderButton = $false
    if ($dialog.ShowDialog($owner) -eq [System.Windows.Forms.DialogResult]::OK) {
        ConvertTo-Json -InputObject $dialog.SelectedPath -Compress
    } else {
        'null'
    }
} finally {
    [AS.Native]::AfterOpening()
    $timer.Dispose()
    $dialog.Dispose()
    $owner.Dispose()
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
