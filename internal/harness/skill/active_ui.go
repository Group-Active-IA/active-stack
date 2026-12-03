package skill

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

const ActiveUI = "active-ui"

const activeUIDoc = "SKILL.md"
const maxSkillBytes = 256 << 10
const activeUIMarker = "\n<!-- active-stack:skill:active-ui sha256="

var errForeignSkill = errors.New("active-ui skill is unowned or has been edited")

// InstallActiveUI installs the single managed skill document and returns a
// guarded undo for callers that run multiple harnesses in one transaction.
func (ins *Installer) InstallActiveUI(h model.Harness, adapters []AgentAdapter, base string) ([]Result, func() error, error) {
	if h.ID != ActiveUI || ins.embeddedFS == nil || h.Source == nil || h.Source.Method != "embed" {
		return nil, nil, errors.New("active-ui requires its embedded skill")
	}
	body, err := fs.ReadFile(ins.embeddedFS, "skills/"+ActiveUI+"/"+activeUIDoc)
	if err != nil {
		return nil, nil, err
	}
	wanted := append(bytes.Clone(body), activeUIFooter(body)...)
	if len(body) == 0 || len(wanted) > maxSkillBytes {
		return nil, nil, errors.New("invalid embedded active-ui document size")
	}
	var results []Result
	undo, err := applyActiveUI(h, adapters, base, func(skillsDir string) (func() error, error) {
		path := filepath.Join(skillsDir, ActiveUI)
		result := Result{SkillPath: path}
		change, err := changeActiveUI(base, path, wanted, &result)
		if err == nil {
			results = append(results, result)
		}
		return change, err
	})
	if err != nil {
		return nil, nil, err
	}
	return results, undo, nil
}

// RemoveActiveUI removes only intact owned documents and leaves extra files in place.
func RemoveActiveUI(h model.Harness, adapters []AgentAdapter, base string) (func() error, error) {
	if h.ID != ActiveUI {
		return nil, errors.New("skill does not belong to active-ui")
	}
	return applyActiveUI(h, adapters, base, func(skillsDir string) (func() error, error) {
		return changeActiveUI(base, filepath.Join(skillsDir, ActiveUI), nil, nil)
	})
}

// ActiveUITargets lists the managed documents changed by this harness.
func ActiveUITargets(h model.Harness, adapters []AgentAdapter, base string) []string {
	var paths []string
	for _, adapter := range adapters {
		dir := adapter.SkillsDir(base)
		if dir != "" && h.SupportsAgent(adapter.Agent()) {
			paths = append(paths, filepath.Join(dir, ActiveUI, activeUIDoc))
		}
	}
	return paths
}

func applyActiveUI(h model.Harness, adapters []AgentAdapter, base string, apply func(string) (func() error, error)) (func() error, error) {
	var changes []func() error
	undo := func() error {
		var err error
		for i := len(changes) - 1; i >= 0; i-- {
			err = errors.Join(err, changes[i]())
		}
		return err
	}
	for _, a := range adapters {
		dir := a.SkillsDir(base)
		if dir == "" || !h.SupportsAgent(a.Agent()) {
			continue
		}
		change, err := apply(dir)
		if err != nil {
			return nil, errors.Join(fmt.Errorf("agent %q: %w", a.Agent(), err), undo())
		}
		if change != nil {
			changes = append(changes, change)
		}
	}
	return undo, nil
}

// OwnsActiveUI reports whether the path contains an intact managed document.
func OwnsActiveUI(base, skillsDir string) (bool, error) {
	root, err := openActiveUI(base, filepath.Join(skillsDir, ActiveUI), false)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errForeignSkill) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer root.Close()
	current, _, err := readActiveUI(root)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errForeignSkill) {
		return false, nil
	}
	return ownsActiveUI(current), err
}

func activeUIFooter(content []byte) []byte {
	return fmt.Appendf(nil, "%s%x -->\n", activeUIMarker, sha256.Sum256(content))
}

func ownsActiveUI(content []byte) bool {
	start := bytes.LastIndex(content, []byte(activeUIMarker))
	return start >= 0 && bytes.Equal(content[start:], activeUIFooter(content[:start]))
}

// Follow only real agent directories under the resolved home or project base.
func openActiveUI(base, path string, create bool) (*os.Root, error) {
	rel, err := filepath.Rel(base, path)
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return nil, fmt.Errorf("active-ui path %q is outside its installation base", path)
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return nil, err
	}
	defer func() {
		if root != nil {
			_ = root.Close()
		}
	}()
	for _, component := range strings.Split(rel, string(filepath.Separator)) {
		info, err := root.Lstat(component)
		if errors.Is(err, fs.ErrNotExist) && create {
			if err = root.Mkdir(component, 0755); err != nil && !errors.Is(err, fs.ErrExist) {
				return nil, err
			}
			info, err = root.Lstat(component)
		}
		if err != nil {
			return nil, err
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%q: %w", path, errForeignSkill)
		}
		next, err := root.OpenRoot(component)
		if err != nil {
			return nil, err
		}
		actual, err := next.Stat(".")
		if err != nil || !os.SameFile(info, actual) {
			_ = next.Close()
			return nil, fmt.Errorf("active-ui directory changed at %q", component)
		}
		_ = root.Close()
		root = next
	}
	opened := root
	root = nil
	return opened, nil
}

func readActiveUI(root *os.Root) ([]byte, fs.FileMode, error) {
	info, err := root.Lstat(activeUIDoc)
	if err != nil {
		return nil, 0, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxSkillBytes {
		return nil, 0, errForeignSkill
	}
	file, err := root.Open(activeUIDoc)
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()
	actual, err := file.Stat()
	if err != nil {
		return nil, 0, err
	}
	if !actual.Mode().IsRegular() || !os.SameFile(info, actual) {
		return nil, 0, errForeignSkill
	}
	content, err := io.ReadAll(io.LimitReader(file, maxSkillBytes+1))
	if len(content) > maxSkillBytes {
		return nil, 0, errForeignSkill
	}
	return content, actual.Mode().Perm(), err
}

func changeActiveUI(base, path string, wanted []byte, result *Result) (func() error, error) {
	remove := wanted == nil
	root, err := openActiveUI(base, path, !remove)
	if remove && (errors.Is(err, fs.ErrNotExist) || errors.Is(err, errForeignSkill)) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	current, mode, err := readActiveUI(root)
	switch {
	case remove && (errors.Is(err, fs.ErrNotExist) || errors.Is(err, errForeignSkill)):
		return nil, nil
	case errors.Is(err, fs.ErrNotExist):
		entries, err := fs.ReadDir(root.FS(), ".")
		if err != nil {
			return nil, err
		}
		if len(entries) != 0 {
			return nil, fmt.Errorf("%q: %w", path, errForeignSkill)
		}
		mode = 0644
	case err != nil:
		return nil, err
	case !ownsActiveUI(current):
		if remove {
			return nil, nil
		}
		return nil, fmt.Errorf("%q: %w", path, errForeignSkill)
	case bytes.Equal(current, wanted):
		result.AlreadyInstalled = true
		return nil, nil
	}
	if err := backup.SnapshotManagedFile(base, backup.ManagedSnapshotDir(base), backup.ManagedFileSnapshot{
		Harness: ActiveUI,
		Path:    filepath.Join(path, activeUIDoc),
		Before:  current,
		After:   wanted,
		Mode:    mode,
	}); err != nil {
		return nil, err
	}

	directory, err := root.Stat(".")
	if err != nil {
		return nil, err
	}
	if err := replaceActiveUI(root, current, wanted, mode); err != nil {
		return nil, err
	}
	return func() error {
		root, err := openActiveUI(base, path, false)
		if err != nil {
			return err
		}
		defer root.Close()
		actual, err := root.Stat(".")
		if err != nil || !os.SameFile(directory, actual) {
			return fmt.Errorf("active-ui directory changed before rollback at %q", path)
		}
		return replaceActiveUI(root, wanted, current, mode)
	}, nil
}

func replaceActiveUI(root *os.Root, expected, wanted []byte, mode fs.FileMode) error {
	if expected == nil {
		return writeActiveUI(root, activeUIDoc, wanted, mode)
	}
	tmp := ".active-stack-skill-" + rand.Text() + ".tmp"
	if wanted != nil {
		if err := writeActiveUI(root, tmp, wanted, mode); err != nil {
			return err
		}
		defer root.Remove(tmp)
	}
	current, _, err := readActiveUI(root)
	if err != nil || !bytes.Equal(expected, current) {
		return fmt.Errorf("preserved changed active-ui document in %q", root.Name())
	}
	if wanted == nil {
		return root.Remove(activeUIDoc)
	}
	return root.Rename(tmp, activeUIDoc)
}

func writeActiveUI(root *os.Root, name string, content []byte, mode fs.FileMode) error {
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	info, _ := file.Stat()
	_, err = file.Write(content)
	err = errors.Join(err, file.Close())
	if err != nil && info != nil {
		if latest, statErr := root.Lstat(name); statErr == nil && os.SameFile(info, latest) {
			_ = root.Remove(name)
		}
	}
	return err
}
