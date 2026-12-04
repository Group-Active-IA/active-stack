package codex

import (
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// Hold each directory without FILE_SHARE_DELETE. A pending file operation
// cannot be redirected by replacing its parent with a junction or moving it.
func pinMediatedParent(directory, parent string) (func(), error) {
	var handles []windows.Handle
	release := func() {
		for _, handle := range handles {
			_ = windows.CloseHandle(handle)
		}
	}
	pin := func(path string) error {
		name, err := windows.UTF16PtrFromString(path)
		if err != nil {
			return err
		}
		handle, err := windows.CreateFile(name, windows.FILE_GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
			nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
		if err != nil {
			return err
		}
		handles = append(handles, handle)
		var info windows.ByHandleFileInformation
		if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
			return err
		}
		if info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return windows.ERROR_DIRECTORY
		}
		return nil
	}
	if err := pin(directory); err != nil {
		release()
		return nil, err
	}
	if parent == "." {
		return release, nil
	}
	for _, component := range strings.Split(parent, string(filepath.Separator)) {
		directory = filepath.Join(directory, component)
		if err := pin(directory); err != nil {
			release()
			return nil, err
		}
	}
	return release, nil
}
