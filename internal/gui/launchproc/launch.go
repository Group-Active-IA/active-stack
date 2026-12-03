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
			exited := make(chan struct{})
			go func() {
				_ = cmd.Wait()
				close(exited)
			}()
			if result.Status != "started" {
				select {
				case <-exited:
				case <-timer.C:
					_ = cmd.Process.Kill()
					<-exited
				}
			}
			return line, nil
		}
	case <-timer.C:
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	return nil, errors.New("panel worker sent no startup response")
}
