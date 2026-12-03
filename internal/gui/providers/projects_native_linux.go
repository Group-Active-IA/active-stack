package providers

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

func pickNativeDirectory(ctx context.Context) (string, error) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return "", errNativePickerUnavailable
	}
	for _, candidate := range []struct {
		path string
		args []string
	}{
		{"/usr/bin/zenity", []string{"--file-selection", "--directory", "--title=Active Stack - Select a project folder"}},
		{"/usr/bin/kdialog", []string{"--getexistingdirectory", "--title", "Active Stack - Select a project folder"}},
	} {
		info, err := os.Stat(candidate.path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		cmd := exec.CommandContext(ctx, candidate.path, candidate.args...)
		cmd.Dir, cmd.WaitDelay = "/", time.Second
		var output nativePickerBuffer
		cmd.Stdout = &output
		if err := cmd.Run(); err != nil {
			var exit *exec.ExitError
			if ctx.Err() == nil && errors.As(err, &exit) && exit.ExitCode() == 1 && output.buffer.Len() == 0 {
				return "", nil
			}
			return "", errNativePickerUnavailable
		}
		return strings.TrimSuffix(output.buffer.String(), "\n"), nil
	}
	return "", errNativePickerUnavailable
}

func canAnchorNativeGit(string) bool {
	var info unix.Statfs_t
	return unix.Statfs("/proc/self/fd", &info) == nil && info.Type == unix.PROC_SUPER_MAGIC
}

func anchorNativeGit(parent *os.Root, name string, expected os.FileInfo) (string, func(), error) {
	if !canAnchorNativeGit(parent.Name()) {
		return "", nil, errNativeWriteUnavailable
	}
	opened, err := parent.Open(name)
	if err != nil {
		return "", nil, ErrProjectUnavailable
	}
	closeDir := func() { _ = opened.Close() }
	info, err := opened.Stat()
	if err != nil || !info.IsDir() || !os.SameFile(expected, info) {
		closeDir()
		return "", nil, ErrProjectUnavailable
	}
	// Go's Linux forkAndExecInChild changes directory before it reshuffles
	// descriptors or execve closes O_CLOEXEC descriptors. The procfs link
	// refers to this directory handle in the child, never to its former path.
	dir := "/proc/self/fd/" + strconv.FormatUint(uint64(opened.Fd()), 10)
	reopened, err := os.Stat(dir)
	if err != nil || !os.SameFile(info, reopened) {
		closeDir()
		return "", nil, errNativeWriteUnavailable
	}
	return dir, closeDir, nil
}
