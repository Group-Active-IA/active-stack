package pipeline

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type targetState struct {
	path    string
	witness string
	info    fs.FileInfo
}

// observeTarget records the target or its closest existing ancestor. The
// ancestor lets us detect replacement of the directory for a pending creation.
func observeTarget(path string) (targetState, error) {
	path = filepath.Clean(path)
	for candidate := path; ; candidate = filepath.Dir(candidate) {
		info, err := os.Stat(candidate)
		if err == nil {
			return targetState{path: path, witness: candidate, info: info}, nil
		}
		if !errors.Is(err, fs.ErrNotExist) || filepath.Dir(candidate) == candidate {
			return targetState{}, err
		}
	}
}

func (s targetState) matches(other targetState) bool {
	if s.witness != other.witness || !os.SameFile(s.info, other.info) || s.info.Mode() != other.info.Mode() {
		return false
	}
	// An unrelated addition to the common parent should not invalidate a
	// preview for a still-missing target.
	if s.witness != s.path {
		return true
	}
	return s.info.Size() == other.info.Size() && s.info.ModTime().Equal(other.info.ModTime())
}
