package launchcontrol

import (
	"os"

	"golang.org/x/sys/unix"
)

func verifyUnixPeer(fd, pid int) error {
	peer, err := unix.GetsockoptXucred(fd, unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
	if err != nil {
		return err
	}
	actualPID, err := unix.GetsockoptInt(fd, unix.SOL_LOCAL, unix.LOCAL_PEERPID)
	if err != nil {
		return err
	}
	if actualPID != pid || peer.Uid != uint32(os.Geteuid()) {
		return ErrNotRunning
	}
	return nil
}
