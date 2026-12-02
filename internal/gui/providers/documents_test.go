package providers

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestProjectDocumentsListsOnlyAllowedMarkdown(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	for _, dir := range []string{"docs", "docs/.private", ".claude", "openspec/changes/demo"} {
		if err := os.MkdirAll(filepath.Join(project, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"README.md", "docs/guide.markdown", "docs/.private/a.md", ".claude/rules.md", "docs/data.txt", "openspec/changes/demo/tasks.md"} {
		if err := os.WriteFile(filepath.Join(project, file), []byte("# Documentation"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r := NewProjectRegistry(home)
	p, err := r.Add(context.Background(), ProjectRequest{Action: "open", Path: project})
	if err != nil {
		t.Fatal(err)
	}
	docs, err := r.ProjectDocuments(p.ID)
	if err != nil || len(docs.Files) != 3 || docs.Files[0].Path != "README.md" {
		t.Fatalf("unexpected document list: %+v, %v", docs, err)
	}
	doc, err := r.ProjectDocument(p.ID, "docs/guide.markdown")
	if err != nil || doc.Markdown != "# Documentation" {
		t.Fatalf("document = %+v, %v", doc, err)
	}
	for _, path := range []string{"../README.md", "docs/.private/a.md", ".claude/rules.md", "docs/data.txt"} {
		if _, err := r.ProjectDocument(p.ID, path); !errors.Is(err, ErrProjectInput) {
			t.Fatalf("read %q: %v", path, err)
		}
	}
}

func TestProjectDocumentsRejectsLinkedPaths(t *testing.T) {
	project, outside := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "linked.md"), []byte("unrelated"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(project, "docs")); err != nil {
		t.Skip(err)
	}
	r := NewProjectRegistry(t.TempDir())
	p, err := r.Add(context.Background(), ProjectRequest{Action: "open", Path: project})
	if err != nil {
		t.Fatal(err)
	}
	docs, err := r.ProjectDocuments(p.ID)
	if err != nil || len(docs.Files) != 0 {
		t.Fatalf("linked documents listed: %+v, %v", docs, err)
	}
	if _, err := r.ProjectDocument(p.ID, "docs/linked.md"); err == nil {
		t.Fatal("accepted linked directory")
	}
}
