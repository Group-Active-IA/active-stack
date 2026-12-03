package filemerge

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ErrNotRealDirectory identifies a link or another non-directory entry.
var ErrNotRealDirectory = errors.New("not a real directory")

// OpenLocalDirectory walks the path from base without following directory links.
// A nonzero createMode allows it to create missing components.
func OpenLocalDirectory(base, path string, createMode fs.FileMode) (*os.Root, error) {
	relative, err := filepath.Rel(base, path)
	if err != nil || !filepath.IsLocal(relative) {
		return nil, fmt.Errorf("directory %q is outside %q", path, base)
	}
	root, err := os.OpenRoot(base)
	if err != nil || relative == "." {
		return root, err
	}
	for _, component := range strings.Split(relative, string(filepath.Separator)) {
		next, err := OpenChildDirectory(root, component, createMode)
		root.Close()
		if err != nil {
			return nil, err
		}
		root = next
	}
	return root, nil
}

// OpenChildDirectory keeps the opened directory handle tied to the directory
// entry inspected without following a link.
func OpenChildDirectory(root *os.Root, name string, createMode fs.FileMode) (*os.Root, error) {
	if !filepath.IsLocal(name) || name == "." || filepath.Base(name) != name {
		return nil, fmt.Errorf("invalid child directory %q", name)
	}
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) && createMode != 0 {
		if err := root.Mkdir(name, createMode); err != nil && !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		info, err = root.Lstat(name)
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%q: %w", name, ErrNotRealDirectory)
	}
	child, err := root.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	actual, err := child.Stat(".")
	if err != nil || !os.SameFile(info, actual) {
		child.Close()
		return nil, fmt.Errorf("directory %q changed while opening", name)
	}
	return child, nil
}
