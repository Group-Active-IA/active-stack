package uninstall

import (
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
)

// writeStep removes its part of a file that other steps also write.
type writeStep struct {
	id, path, content string
	guard             bool
	fail              error
	manifest          *backup.Manifest
}

func (s *writeStep) ID() string                     { return s.id }
func (s *writeStep) setManifest(m *backup.Manifest) { s.manifest = m }
func (s *writeStep) Run() error {
	if err := os.WriteFile(s.path, []byte(s.content), 0o644); err != nil {
		return err
	}
	if s.guard {
		s.manifest.GuardRollback(s.path, sha256.Sum256([]byte(s.content)))
	}
	return s.fail
}
func (s *writeStep) Rollback() error { return restoreFn(*s.manifest) }

// Several steps take their section out of AGENTS.md. The rollback took the
// second write for an edit of the user and left the file without its sections.
func TestFailedUninstallRestoresASharedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "AGENTS.md")
	if err := os.WriteFile(path, []byte("mine + A + B"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifest, err := backup.NewSnapshotter().Create(t.TempDir(), []string{path})
	if err != nil {
		t.Fatal(err)
	}
	steps := shareManifest([]pipeline.Step{
		&writeStep{id: "a", path: path, content: "mine + B", guard: true},
		&writeStep{id: "b", path: path, content: "mine", fail: errors.New("disk full")},
	}, &manifest)
	result := pipeline.NewOrchestrator(pipeline.DefaultRollbackPolicy()).Execute(pipeline.StagePlan{Apply: steps})
	if result.Err == nil || !result.Rollback.Success {
		t.Errorf("result = %v, rollback = %+v", result.Err, result.Rollback)
	}
	if got, _ := os.ReadFile(path); string(got) != "mine + A + B" {
		t.Errorf("AGENTS.md = %q", got)
	}
}
