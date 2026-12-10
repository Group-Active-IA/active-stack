package session

import (
	"os"
	"path/filepath"
)

func canonicalCodexProject(root *os.Root) (string, error) {
	directory := root.Name()
	canonical, resolveErr := filepath.EvalSymlinks(directory)
	opened, rootErr := root.Stat(".")
	current, pathErr := os.Lstat(directory)
	if resolveErr != nil || canonical != directory || rootErr != nil || pathErr != nil ||
		!current.IsDir() || !os.SameFile(opened, current) {
		return "", ErrNotFound
	}
	return directory, nil
}
