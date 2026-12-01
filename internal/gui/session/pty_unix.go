//go:build (darwin || linux) && !android

package session

import (
	"os"
	"os/exec"
	"sync"
	"syscall"

	"github.com/creack/pty"
)

type unixTerminal struct {
	*os.File
	cmd       *exec.Cmd
	closeOnce sync.Once
}

func terminalSupported() bool { return true }

func startTerminal(path string, args []string, dir string, cols, rows uint16) (process, error) {
	cmd := exec.Command(path, args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "TERM=xterm-256color")
	file, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: cols, Rows: rows})
	if err != nil {
		return nil, err
	}
	return &unixTerminal{File: file, cmd: cmd}, nil
}

func (p *unixTerminal) Resize(cols, rows uint16) error {
	return pty.Setsize(p.File, &pty.Winsize{Cols: cols, Rows: rows})
}

func (p *unixTerminal) Wait() error { return p.cmd.Wait() }

func (p *unixTerminal) Close() error {
	var err error
	p.closeOnce.Do(func() {
		// pty starts a session leader. Kill that group even if the leader
		// already exited, so a child keeping the console open is also reaped.
		_ = syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
		err = p.File.Close()
	})
	return err
}
