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

	if approved.Operation == drivers.EditFile {
		original, identity, err := readMediatedFile(root, name)
		if err != nil {
			return drivers.ErrRequestGone
		}
		before, after := oneHunk(change.Diff, original)
		if before != approved.Before || after != approved.After {
			return drivers.ErrRequestGone
		}
		content := bytes.Replace(original, []byte(before), []byte(after), 1)
		return replaceMediatedFile(directory, name, identity, original, content)
	}

	// Stage at the root so no target content is published if writing fails.
	// The temporary file is exclusive and never inferred from model input.
	temp, err := mediatedStageName()
	if err != nil {
		return err
	}
	file, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(temp)
	if err := writeMediatedStage(file, []byte(approved.After)); err != nil {
		return err
	}

	if current, ok := reviewableChange(directory, change, approved.ID); !ok || current != approved {
		return drivers.ErrRequestGone
	}
	// Link refuses to overwrite a file or link placed at the destination
	// after the preview.
	return root.Link(temp, name)
}

func mediatedStageName() (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	return ".active-stack-patch-" + hex.EncodeToString(random[:]), nil
}

func writeMediatedStage(file *os.File, content []byte) error {
	_, err := file.Write(content)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	return closeErr
}

const maxMediatedFile = 1 << 20

func readMediatedFile(root *os.Root, name string) ([]byte, os.FileInfo, error) {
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
	content, err := readMediatedContents(file)
	return content, opened, err
}

func readMediatedContents(file *os.File) ([]byte, error) {
	content, err := io.ReadAll(io.LimitReader(file, maxMediatedFile+1))
	if err != nil || len(content) > maxMediatedFile || !validText(string(content)) {
		return nil, drivers.ErrRequestGone
	}
	return content, nil
}
