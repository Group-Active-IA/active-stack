//go:build !darwin

package codex

import "os/exec"

func isolatedMachineConfigAbsent() bool         { return false }
func isolateScheduledProcess(_ *exec.Cmd)       {}
func isolatedProcessGroupGone(_ *exec.Cmd) bool { return false }
