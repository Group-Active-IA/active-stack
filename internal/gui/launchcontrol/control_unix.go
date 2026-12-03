//go:build darwin || linux

package launchcontrol

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

func makePrivateDir(path string) error { return os.Mkdir(path, 0700) }

func checkPrivateDir(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 || !ownedByCaller(info) {
		return errors.New("managed panel control directory must be private to the current user")
	}
	return nil
}

func ownedByCaller(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Uid == uint32(os.Geteuid())
}

func lockExclusive(file *os.File) error {
	err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) {
		return ErrRunning
	}
	return err
}

func socketPath(profile string, create bool) (string, error) {
	path := filepath.Join(profile, "panel.sock")
	if len(path) < 104 {
		return path, nil
	}
	// Darwin accepts at most 103 path bytes. Use a private, stable short
	// directory when the profile path cannot fit in sockaddr_un.
	base := "/tmp"
	if info, err := os.Stat(base); err != nil || !info.IsDir() {
		base = os.TempDir()
	}
	hash := sha256.Sum256([]byte(profile))
	short := filepath.Join(base, fmt.Sprintf("active-stack-%d-%x", os.Geteuid(), hash[:16]))
	if create {
		if err := makePrivateDir(short); err != nil && !errors.Is(err, os.ErrExist) {
			return "", err
		}
	}
	if err := checkPrivateDir(short); err != nil {
		return "", err
	}
	return filepath.Join(short, "panel.sock"), nil
}

func listenControl(profile string) (net.Listener, error) {
	path, err := socketPath(profile, true)
	if err != nil {
		return nil, err
	}
	if old, err := os.Lstat(path); err == nil {
		if old.Mode()&os.ModeSocket == 0 || !ownedByCaller(old) {
			return nil, errors.New("managed panel control path is not an owned socket")
		}
		// We hold the profile lock, so an owned socket here is stale.
		if err := os.Remove(path); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0600); err != nil {
		_ = listener.Close()
		return nil, err
	}
	return listener, nil
}

func dialControl(ctx context.Context, profile string) (net.Conn, error) {
	path, err := socketPath(profile, false)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSocket == 0 || info.Mode().Perm()&0077 != 0 || !ownedByCaller(info) {
		return nil, ErrNotRunning
	}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "unix", path)
	if errors.Is(err, unix.ECONNREFUSED) {
		return nil, ErrNotRunning
	}
	return conn, err
}

func verifyPeer(conn net.Conn, pid int) error {
	unixConn, ok := conn.(*net.UnixConn)
	if !ok {
		return ErrNotRunning
	}
	raw, err := unixConn.SyscallConn()
	if err != nil {
		return err
	}
	var peerErr error
	if err := raw.Control(func(fd uintptr) { peerErr = verifyUnixPeer(int(fd), pid) }); err != nil {
		return err
	}
	return peerErr
}
