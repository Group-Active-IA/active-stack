package launchcontrol

import (
	"os"

	"golang.org/x/sys/unix"
)

func verifyUnixPeer(fd, pid int) error {
	peer, err := unix.GetsockoptUcred(fd, unix.SOL_SOCKET, unix.SO_PEERCRED)
	if err != nil {
		return err
	}
	if int(peer.Pid) != pid || peer.Uid != uint32(os.Geteuid()) {
		return ErrNotRunning
	}
	return nil
}
