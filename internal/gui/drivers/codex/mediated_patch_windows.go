package codex

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

var (
	mediatedKTM               = windows.NewLazySystemDLL("ktmw32.dll")
	createMediatedTransaction = mediatedKTM.NewProc("CreateTransaction")
	commitMediatedTransaction = mediatedKTM.NewProc("CommitTransaction")

	mediatedKernel32             = windows.NewLazySystemDLL("kernel32.dll")
	createMediatedTransactedFile = mediatedKernel32.NewProc("CreateFileTransactedW")
	moveMediatedTransactedFile   = mediatedKernel32.NewProc("MoveFileTransactedW")
)

// replaceMediatedFile locks the exact predecessor in a file transaction before
// the final identity and content checks. TxF retains the lock after its file
// handle closes, so publishing the staged file has no compare/rename gap.
// If the volume or operating system cannot provide TxF, stop before writing.
func replaceMediatedFile(directory, name string, identity os.FileInfo, original, updated []byte) error {
	tx, err := beginMediatedTransaction()
	if err != nil {
		return err
	}
	defer windows.CloseHandle(tx) // An uncommitted transaction is rolled back.

	target := filepath.Join(directory, name)
	locked, err := openMediatedTransacted(tx, target, windows.OPEN_EXISTING)
	if err != nil {
		return err
	}
	info, statErr := locked.Stat()
	data, readErr := readMediatedContents(locked)
	closeErr := locked.Close()
	if statErr != nil || readErr != nil || closeErr != nil || !info.Mode().IsRegular() ||
		!os.SameFile(info, identity) || !bytes.Equal(data, original) {
		return drivers.ErrRequestGone
	}

	temp, err := mediatedStageName()
	if err != nil {
		return err
	}
	source := filepath.Join(directory, temp)
	staged, err := openMediatedTransacted(tx, source, windows.CREATE_NEW)
	if err != nil {
		return err
	}
	if err := writeMediatedStage(staged, updated); err != nil {
		return err
	}

	from, err := windows.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	moved, _, moveErr := moveMediatedTransactedFile.Call(uintptr(unsafe.Pointer(from)), uintptr(unsafe.Pointer(to)),
		0, 0, uintptr(windows.MOVEFILE_REPLACE_EXISTING), uintptr(tx))
	if moved == 0 {
		return moveErr
	}
	committed, _, commitErr := commitMediatedTransaction.Call(uintptr(tx))
	if committed == 0 {
		return commitErr
	}
	return nil
}

func beginMediatedTransaction() (windows.Handle, error) {
	for _, procedure := range []*windows.LazyProc{createMediatedTransaction, commitMediatedTransaction,
		createMediatedTransactedFile, moveMediatedTransactedFile} {
		if err := procedure.Find(); err != nil {
			return windows.InvalidHandle, err
		}
	}
	handle, _, err := createMediatedTransaction.Call(0, 0, 0, 0, 0, 0, 0)
	if windows.Handle(handle) == windows.InvalidHandle || handle == 0 {
		return windows.InvalidHandle, err
	}
	return windows.Handle(handle), nil
}

func openMediatedTransacted(tx windows.Handle, path string, disposition uint32) (*os.File, error) {
	pathName, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	const access = windows.GENERIC_READ | windows.GENERIC_WRITE | windows.DELETE
	const share = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE
	handle, _, callErr := createMediatedTransactedFile.Call(uintptr(unsafe.Pointer(pathName)), access, share,
		0, uintptr(disposition), windows.FILE_FLAG_OPEN_REPARSE_POINT, 0, uintptr(tx), 0, 0)
	if windows.Handle(handle) == windows.InvalidHandle || handle == 0 {
		return nil, callErr
	}
	file := os.NewFile(handle, path)
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(handle), &info); err != nil {
		file.Close()
		return nil, err
	}
	if info.FileAttributes&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT) != 0 {
		file.Close()
		return nil, drivers.ErrRequestGone
	}
	return file, nil
}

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
