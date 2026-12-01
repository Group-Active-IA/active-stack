package pipeline

import (
	"crypto/sha256"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

type targetState struct {
	path    string
	witness string
	info    fs.FileInfo
	digest  [sha256.Size]byte
}

// observeTarget records the target or its closest existing ancestor. The
// ancestor lets us detect replacement of the directory for a pending creation.
func observeTarget(path string) (targetState, error) {
	path = filepath.Clean(path)
	for candidate := path; ; candidate = filepath.Dir(candidate) {
		info, err := os.Stat(candidate)
		if err == nil {
			state := targetState{path: path, witness: candidate, info: info}
			if candidate == path && info.Mode().IsRegular() {
				if err := state.readDigest(); err != nil {
					return targetState{}, err
				}
			}
			return state, nil
		}
		if !errors.Is(err, fs.ErrNotExist) || filepath.Dir(candidate) == candidate {
			return targetState{}, err
		}
	}
}

func (s *targetState) readDigest() error {
	file, err := os.Open(s.path)
	if err != nil {
		return err
	}
	defer file.Close()
	before, err := file.Stat()
	if err != nil {
		return err
	}
	if !sameTargetFile(s.info, before) {
		return ErrPlanChanged
	}
	hash := sha256.New()
	read, err := io.Copy(hash, io.LimitReader(file, before.Size()+1))
	if err != nil {
		return err
	}
	after, err := file.Stat()
	if err != nil {
		return err
	}
	if read != before.Size() || !sameTargetFile(before, after) {
		return ErrPlanChanged
	}
	copy(s.digest[:], hash.Sum(nil))
	return nil
}

func sameTargetFile(first, second fs.FileInfo) bool {
	return os.SameFile(first, second) && first.Mode() == second.Mode() &&
		first.Size() == second.Size() && first.ModTime().Equal(second.ModTime())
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
	return sameTargetFile(s.info, other.info) && s.digest == other.digest
}
