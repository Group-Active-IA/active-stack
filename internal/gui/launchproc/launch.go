// Package launchproc starts a detached panel worker and reads its private startup response.
package launchproc

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"time"
)

const startupTimeout = 25 * time.Second

// ErrWorkerUnreaped means the candidate may still be using the executable or profile.
var ErrWorkerUnreaped = errors.New("could not confirm that the panel worker exited")

// Start starts a worker using the supplied Active Stack executable.
func Start(exe string, args []string) ([]byte, error) {
	return start(exe, args, startupTimeout)
}

func start(exe string, args []string, timeout time.Duration) ([]byte, error) {
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	defer writer.Close()

	cmd := exec.Command(exe, args...)
	cmd.Stdout = writer
	if err := detach(cmd); err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	_ = writer.Close()
	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	response := make(chan []byte, 1)
	go func() {
		lines := bufio.NewScanner(reader)
		lines.Buffer(make([]byte, 512), 4096)
		if lines.Scan() {
			response <- lines.Bytes()
			return
		}
		response <- nil
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case line := <-response:
		var result struct{ Status string }
		if json.Unmarshal(line, &result) == nil && result.Status != "" {
			if result.Status != "started" {
				select {
				case <-exited:
				case <-timer.C:
					if err := reapWorker(cmd.Process.Kill, exited, 2*time.Second); err != nil {
						return nil, err
					}
				}
			}
			return line, nil
		}
	case <-timer.C:
	}
	if err := reapWorker(cmd.Process.Kill, exited, 2*time.Second); err != nil {
		return nil, err
	}
	return nil, errors.New("panel worker sent no startup response")
}

func reapWorker(kill func() error, exited <-chan struct{}, timeout time.Duration) error {
	err := kill()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-exited:
		return nil
	case <-timer.C:
		return errors.Join(ErrWorkerUnreaped, err)
	}
}
