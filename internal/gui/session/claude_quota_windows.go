package session

import (
	"encoding/base64"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

func mkdirPrivateQuotaRun(parent *os.Root, name string) error {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return err
	}
	attrs := windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	p, err := windows.UTF16PtrFromString(filepath.Join(parent.Name(), name))
	if err != nil {
		return err
	}
	return windows.CreateDirectory(p, &attrs)
}

func tryClaudeQuotaWriteLock(f *os.File) bool {
	var offset windows.Overlapped
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
		0, 1, 0, &offset) == nil
}

func quotaStatusLineCommand(exe, run, token string) (string, error) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return "", err
	}
	powerShell := filepath.ToSlash(filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"))
	// An unquoted system path is parsed identically by both Windows PowerShell
	// and Git Bash. Decline unsupported layouts instead of invoking a shell
	// command resolved from the project's PATH.
	const safe = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_:/."
	if strings.ContainsFunc(powerShell, func(r rune) bool { return !strings.ContainsRune(safe, r) }) {
		return "", ErrUnavailable
	}
	script := "& '" + strings.ReplaceAll(exe, "'", "''") + "' " + claudeQuotaCommand + " " + run + " " + token
	encoded := utf16.Encode([]rune(script))
	payload := make([]byte, 2*len(encoded))
	for i, word := range encoded {
		binary.LittleEndian.PutUint16(payload[2*i:], word)
	}
	return powerShell + " -NoLogo -NoProfile -NonInteractive -EncodedCommand " + base64.StdEncoding.EncodeToString(payload), nil
}
