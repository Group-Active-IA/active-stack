//go:build !windows

package session

import (
	"os"
	"strings"
)

func mkdirPrivateQuotaRun(parent *os.Root, name string) error {
	return parent.Mkdir(name, 0o700)
}

func quotaStatusLineCommand(exe, run, token string) (string, error) {
	quoted := "'" + strings.ReplaceAll(exe, "'", "'\"'\"'") + "'"
	return quoted + " " + claudeQuotaCommand + " " + run + " " + token, nil
}
