package launchcontrol

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"unsafe"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

func makePrivateDir(path string) error {
	sid, err := userSID()
	if err != nil {
		return err
	}
	sddl := "O:" + sid.String() + "D:P(A;OICI;FA;;;" + sid.String() + ")"
	descriptor, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	attributes := windows.SecurityAttributes{
		Length:             uint32(unsafe.Sizeof(windows.SecurityAttributes{})),
		SecurityDescriptor: descriptor,
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return windows.CreateDirectory(name, &attributes)
}

func checkPrivateDir(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("managed panel control path must be a directory")
	}
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	return checkPrivateDescriptor(sd)
}

func userSID() (*windows.SID, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return user.User.Sid, nil
}

func checkPrivateDescriptor(sd *windows.SECURITY_DESCRIPTOR) error {
	refused := errors.New("managed panel control access must be private to the current user")
	sid, err := userSID()
	if err != nil {
		return err
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return err
	}
	if owner == nil || !owner.Equals(sid) {
		return refused
	}
	acl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	if acl == nil || acl.AceCount != 1 {
		return refused
	}
	var ace *windows.ACCESS_ALLOWED_ACE
	if err := windows.GetAce(acl, 0, &ace); err != nil {
		return err
	}
	if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE ||
		!(*windows.SID)(unsafe.Pointer(&ace.SidStart)).Equals(sid) {
		return refused
	}
	return nil
}

func lockExclusive(file *os.File) error {
	var offset windows.Overlapped
	err := windows.LockFileEx(windows.Handle(file.Fd()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &offset)
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return ErrRunning
	}
	return err
}

func pipeName(profile string, sid *windows.SID) string {
	// Windows paths and pipe names are normally case-insensitive.
	hash := sha256.Sum256([]byte(strings.ToLower(profile) + "\x00" + sid.String()))
	return fmt.Sprintf(`\\.\pipe\active-stack-gui-%x`, hash[:16])
}

func listenControl(profile string) (net.Listener, error) {
	sid, err := userSID()
	if err != nil {
		return nil, err
	}
	// winio makes the first instance exclusive and requests
	// FILE_PIPE_REJECT_REMOTE_CLIENTS for each instance of the pipe.
	return winio.ListenPipe(pipeName(profile, sid), &winio.PipeConfig{
		SecurityDescriptor: "O:" + sid.String() + "D:P(A;;GA;;;" + sid.String() + ")",
	})
}

func dialControl(ctx context.Context, profile string) (net.Conn, error) {
	sid, err := userSID()
	if err != nil {
		return nil, err
	}
	return winio.DialPipeContext(ctx, pipeName(profile, sid))
}

func verifyPeer(conn net.Conn, pid int) error {
	pipe, ok := conn.(interface{ Fd() uintptr })
	if !ok {
		return ErrNotRunning
	}
	handle := windows.Handle(pipe.Fd())
	var actualPID uint32
	if err := windows.GetNamedPipeServerProcessId(handle, &actualPID); err != nil {
		return err
	}
	if int(actualPID) != pid {
		return ErrNotRunning
	}
	sd, err := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	return checkPrivateDescriptor(sd)
}
