//go:build (darwin || linux) && !android

package session

import (
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/creack/pty"
)

type unixTerminal struct {
	*os.File
	cmd       *exec.Cmd
	closeOnce sync.Once
	stopOnce  sync.Once
}

func terminalSupported() bool { return true }

func startTerminal(path string, args []string, dir string, cols, rows uint16) (process, error) {
	cmd := exec.Command(path, args...)
	cmd.Dir = dir
	cmd.Env = append(drivers.WithoutClaudeSession(cmd.Environ()), "TERM=xterm-256color")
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

// After the leader exits, stop any remaining members of its process group
// so the slave can close. Keep the master open long enough to drain its
// output. Bound the wait in case another process still holds the slave.
func (p *unixTerminal) drainAfterExit(readDone <-chan struct{}) {
	p.stopGroup()
	drainTerminalOutput(readDone)
}

func drainTerminalOutput(readDone <-chan struct{}) {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-readDone:
	case <-timer.C:
	}
}

func (p *unixTerminal) stopGroup() {
	p.stopOnce.Do(func() {
		_ = syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
	})
}

func (p *unixTerminal) Close() error {
	var err error
	p.closeOnce.Do(func() {
		p.stopGroup()
		err = p.File.Close()
	})
	return err
}
