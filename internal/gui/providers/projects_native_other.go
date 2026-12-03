//go:build !windows && !linux && !darwin

package providers

import (
	"context"
	"os"
)

func pickNativeDirectory(context.Context) (string, error) { return "", errNativePickerUnavailable }

func canAnchorNativeGit(string) bool { return false }

func anchorNativeGit(*os.Root, string, os.FileInfo) (string, func(), error) {
	return "", nil, errNativeWriteUnavailable
}
