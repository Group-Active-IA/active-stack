package providers

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

const macDirectoryDialog = `
try
    return POSIX path of (choose folder with prompt "Active Stack - Select a project folder")
on error number -128
    return "CANCEL"
end try
`

func pickNativeDirectory(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", macDirectoryDialog)
	cmd.Dir, cmd.WaitDelay = "/", time.Second
	var output nativePickerBuffer
	cmd.Stdout = &output
	if err := cmd.Run(); err != nil {
		return "", errNativePickerUnavailable
	}
	path := strings.TrimSuffix(output.buffer.String(), "\n")
	if path == "CANCEL" {
		return "", nil
	}
	return path, nil
}

func canAnchorNativeGit(string) bool { return false }

func anchorNativeGit(*os.Root, string, os.FileInfo) (string, func(), error) {
	return "", nil, errNativeWriteUnavailable
}
