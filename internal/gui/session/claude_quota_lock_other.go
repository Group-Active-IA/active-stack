//go:build !darwin && !linux && !windows

package session

import "os"

func tryClaudeQuotaWriteLock(_ *os.File) bool { return false }
