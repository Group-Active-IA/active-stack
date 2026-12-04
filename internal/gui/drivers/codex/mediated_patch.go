package codex

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

// applyMediatedPatch publishes only the approved text. It never gives the
// native runtime write permission and never opens an existing inode to write.
func applyMediatedPatch(directory string, change fileChange, approved drivers.Approval) error {
	if current, ok := reviewableChange(directory, change, approved.ID); !ok || current != approved {
		return drivers.ErrRequestGone
	}
	name, err := filepath.Localize(approved.Path)
	if err != nil {
		return drivers.ErrRequestGone
	}
	releaseParent, err := pinMediatedParent(directory, filepath.Dir(name))
	if err != nil {
		return drivers.ErrRequestGone
	}
	defer releaseParent()
	root, err := os.OpenRoot(directory)
	if err != nil {
		return drivers.ErrRequestGone
	}
	defer root.Close()

	content := []byte(approved.After)
	mode := os.FileMode(0600)
	var original []byte
	var identity os.FileInfo
	if approved.Operation == drivers.EditFile {
		original, identity, err = readMediatedFile(root, name)
		if err != nil {
			return drivers.ErrRequestGone
		}
		before, after := oneHunk(change.Diff, original)
		if before != approved.Before || after != approved.After {
			return drivers.ErrRequestGone
		}
		content = bytes.Replace(original, []byte(before), []byte(after), 1)
		mode = identity.Mode().Perm()
	}

	// Stage at the root so no target content is published if writing fails.
	// The temporary file is exclusive and never inferred from model input.
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	temp := ".active-stack-patch-" + hex.EncodeToString(random[:])
	file, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	defer root.Remove(temp)
	_, err = file.Write(content)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}

	if current, ok := reviewableChange(directory, change, approved.ID); !ok || current != approved {
		return drivers.ErrRequestGone
	}
	if approved.Operation == drivers.CreateFile {
		// Link publishes the completed bytes while refusing to overwrite a
		// file or link placed at the destination after the preview.
		return root.Link(temp, name)
	}
	current, finalIdentity, err := readMediatedFile(root, name)
	if err != nil || !os.SameFile(identity, finalIdentity) || !bytes.Equal(original, current) {
		return drivers.ErrRequestGone
	}
	return root.Rename(temp, name)
}

func readMediatedFile(root *os.Root, name string) ([]byte, os.FileInfo, error) {
	const maxMediatedFile = 1 << 20
	identity, err := root.Lstat(name)
	if err != nil || !identity.Mode().IsRegular() || identity.Size() > maxMediatedFile {
		return nil, nil, drivers.ErrRequestGone
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(identity, opened) {
		return nil, nil, drivers.ErrRequestGone
	}
	content, err := io.ReadAll(io.LimitReader(file, maxMediatedFile+1))
	if err != nil || len(content) > maxMediatedFile || !validText(string(content)) {
		return nil, nil, drivers.ErrRequestGone
	}
	return content, opened, nil
}
