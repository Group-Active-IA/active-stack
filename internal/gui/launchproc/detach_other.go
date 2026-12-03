//go:build !unix && !windows

package launchproc

import (
	"errors"
	"os/exec"
)

func detach(_ *exec.Cmd) error {
	return errors.New("detached panel startup is unavailable on this platform")
}
