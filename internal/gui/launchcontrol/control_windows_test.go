package launchcontrol

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestRejectsSharedControlDirectory(t *testing.T) {
	home := t.TempDir()
	parent := filepath.Join(home, ".active-stack")
	if err := os.Mkdir(parent, 0700); err != nil {
		t.Fatal(err)
	}
	sid, err := userSID()
	if err != nil {
		t.Fatal(err)
	}
	sd, err := windows.SecurityDescriptorFromString("O:" + sid.String() + "D:P(A;OICI;FA;;;WD)")
	if err != nil {
		t.Fatal(err)
	}
	path, err := windows.UTF16PtrFromString(filepath.Join(parent, "gui-launcher"))
	if err != nil {
		t.Fatal(err)
	}
	attrs := windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	if err := windows.CreateDirectory(path, &attrs); err != nil {
		t.Fatal(err)
	}
	if lease, err := Acquire(home); err == nil {
		_ = lease.Close()
		t.Fatal("accepted a control directory readable by other users")
	}
}
