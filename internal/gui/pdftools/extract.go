package pdftools

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const maxEntries = 5000

// extractZip unpacks archive into dest (an existing empty folder). A single
// top-level folder shared by every entry is dropped. It refuses names that
// leave dest (zip-slip), links, anything but regular files and folders, more
// than maxEntries entries, and more than limit bytes once unpacked.
func extractZip(archive, dest string, limit int64) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer zr.Close()
	if len(zr.File) == 0 || len(zr.File) > maxEntries {
		return errors.New("unexpected entry count")
	}
	var declared uint64
	for _, f := range zr.File {
		declared += f.UncompressedSize64
	}
	if declared > uint64(limit) {
		return errors.New("package too large once unpacked")
	}
	strip := commonRoot(zr.File)
	remaining := limit
	for _, f := range zr.File {
		name, err := cleanName(f.Name, strip)
		if err != nil {
			return err
		}
		if name == "" {
			continue
		}
		target := filepath.Join(dest, filepath.FromSlash(name))
		if rel, err := filepath.Rel(dest, target); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("entry %q leaves the folder", f.Name)
		}
		mode := f.Mode()
		switch {
		case mode.IsDir():
			if err := os.MkdirAll(target, 0o700); err != nil {
				return err
			}
		case mode.IsRegular():
			if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
				return err
			}
			n, err := writeEntry(f, target, remaining)
			if err != nil {
				return err
			}
			remaining -= n
		default:
			return fmt.Errorf("entry %q is not a regular file", f.Name)
		}
	}
	return nil
}

func writeEntry(f *zip.File, target string, remaining int64) (int64, error) {
	in, err := f.Open()
	if err != nil {
		return 0, err
	}
	defer in.Close()
	// O_EXCL: never write through something that already exists (a link included).
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(out, io.LimitReader(in, remaining+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > remaining {
		err = errors.New("package too large once unpacked")
	}
	return n, err
}

// commonRoot is "dir/" when every entry lives under the same top folder.
func commonRoot(files []*zip.File) string {
	root := ""
	for _, f := range files {
		name := strings.ReplaceAll(f.Name, "\\", "/")
		first, rest, found := strings.Cut(name, "/")
		if !found && !f.FileInfo().IsDir() {
			return ""
		}
		if first == "" || (root != "" && first != root) {
			return ""
		}
		root = first
		_ = rest
	}
	if root == "" {
		return ""
	}
	return root + "/"
}

func cleanName(name, strip string) (string, error) {
	name = strings.ReplaceAll(name, "\\", "/")
	if strings.HasPrefix(name, "/") || strings.Contains(name, ":") || strings.ContainsRune(name, 0) {
		return "", fmt.Errorf("entry %q is not relative", name)
	}
	name = strings.TrimPrefix(name, strip)
	if name == "" || name == strings.TrimSuffix(strip, "/") {
		return "", nil
	}
	clean := path.Clean(name)
	if clean == ".." || strings.HasPrefix(clean, "../") || clean == "." {
		return "", fmt.Errorf("entry %q leaves the folder", name)
	}
	return clean, nil
}
