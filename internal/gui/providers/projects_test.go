package providers

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestProjectRegistryPersistsWithoutWritingInsideProject(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	file := filepath.Join(project, "README.md")
	if err := os.WriteFile(file, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	reg := NewProjectRegistry(home)
	p, err := reg.Add(context.Background(), ProjectRequest{Action: "open", Path: project})
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(project)
	if err != nil || len(entries) != 1 || entries[0].Name() != "README.md" {
		t.Fatalf("project contents: %v %v", entries, err)
	}
	reg = NewProjectRegistry(home)
	list, err := reg.List()
	if err != nil || len(list) != 1 || list[0].ID != p.ID {
		t.Fatalf("persisted projects: %+v %v", list, err)
	}
	if _, err := os.Stat(filepath.Join(home, ".active-stack", "gui", "projects", p.ID+".json")); err != nil {
		t.Fatal(err)
	}
	data, err := reg.ReadFile(p.ID, "README.md", 100)
	if err != nil || string(data) != "existing" {
		t.Fatalf("read: %s %v", data, err)
	}
	for _, path := range []string{"../README.md", filepath.Join(project, "README.md")} {
		if _, err := reg.ReadFile(p.ID, path, 100); err == nil {
			t.Fatalf("allowed %q", path)
		}
	}
	if _, err := reg.ReadFile("unregistered", "README.md", 100); err == nil {
		t.Fatal("accepted unregistered project")
	}
}

func TestProjectRegistryRejectsSymlinkOutsideProject(t *testing.T) {
	project := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(project, "link")); err != nil {
		t.Skip(err)
	}
	reg := NewProjectRegistry(t.TempDir())
	p, err := reg.Add(context.Background(), ProjectRequest{Action: "open", Path: project})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reg.ReadFile(p.ID, "link", 100); err == nil {
		t.Fatal("allowed file outside project")
	}
}

func TestProjectRegistryFailedCloneRemovesEmptyDestination(t *testing.T) {
	parent := t.TempDir()
	reg := NewProjectRegistry(t.TempDir())
	reg.runGit = func(context.Context, string, ...string) error {
		return errors.New("clone failed")
	}
	req := ProjectRequest{Action: "clone", Path: parent, URL: "https://example.org/team/demo.git", Confirmed: true}
	if _, err := reg.Add(context.Background(), req); err == nil {
		t.Fatal("clone succeeded")
	}
	dest := filepath.Join(parent, "demo")
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("destination: %v", err)
	}
	if err := os.Mkdir(dest, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.Add(context.Background(), req); err == nil {
		t.Fatal("accepted existing destination")
	}
	if _, err := os.Stat(dest); err != nil {
		t.Fatal(err)
	}
	list, err := reg.List()
	if len(list) != 0 || err != nil {
		t.Fatalf("failed operation left project: %v %v", list, err)
	}
}

func TestProjectRegistryFailedGitPreservesForeignFiles(t *testing.T) {
	for _, action := range []string{"create", "clone"} {
		t.Run(action, func(t *testing.T) {
			parent := t.TempDir()
			reg := NewProjectRegistry(t.TempDir())
			reg.runGit = func(_ context.Context, dir string, _ ...string) error {
				if err := os.WriteFile(filepath.Join(dir, "external.txt"), []byte("keep me"), 0o600); err != nil {
					t.Fatal(err)
				}
				return errors.New("git failed")
			}
			req := ProjectRequest{Action: action, Path: parent, Name: "demo", URL: "https://example.org/team/demo.git", Confirmed: true}
			if _, err := reg.Add(context.Background(), req); !errors.Is(err, ErrProjectGit) {
				t.Fatalf("git failure = %v", err)
			}
			data, err := os.ReadFile(filepath.Join(parent, "demo", "external.txt"))
			if err != nil || string(data) != "keep me" {
				t.Fatalf("foreign file = %q, %v", data, err)
			}
			got, err := reg.List()
			if err != nil || len(got) != 0 {
				t.Fatalf("registered failed project: %v, %v", got, err)
			}
		})
	}
}

func TestProjectRegistryCreatesGitRepositoryOnlyAfterConfirmation(t *testing.T) {
	home := t.TempDir()
	reg := NewProjectRegistry(home)
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatal(err)
	}
	req := ProjectRequest{Action: "create", Path: home, Name: "new-project"}
	if _, err := reg.Add(context.Background(), req); !errors.Is(err, ErrProjectInput) {
		t.Fatalf("unconfirmed = %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, req.Name)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unconfirmed destination: %v", err)
	}
	req.Confirmed = true
	p, err := reg.Add(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(p.Path, ".git")); err != nil {
		t.Fatal(err)
	}
}

func TestProjectRegistryChooserListsOnlyVisibleDirectories(t *testing.T) {
	home := t.TempDir()
	for _, name := range []string{"visible", ".hidden"} {
		if err := os.Mkdir(filepath.Join(home, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(home, "a-file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	reg := NewProjectRegistry(home)
	folders, err := reg.directory("")
	if err != nil || len(folders.Children) != 1 || folders.Children[0] != "visible" {
		t.Fatalf("folders = %+v, %v", folders, err)
	}
	for _, selection := range []string{"../", ".hidden", "visible/.."} {
		if _, err := reg.directory(selection); err == nil {
			t.Fatalf("accepted %q", selection)
		}
	}
}

func TestProjectRegistryRejectsAReplacedRoot(t *testing.T) {
	parent := t.TempDir()
	project := filepath.Join(parent, "project")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	reg := NewProjectRegistry(t.TempDir())
	p, err := reg.Add(context.Background(), ProjectRequest{Action: "open", Path: project})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(project, filepath.Join(parent, "original")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), project); err != nil {
		t.Skip(err)
	}
	if root, err := reg.OpenProject(p.ID); err == nil {
		root.Close()
		t.Fatal("accepted a replaced project root symlink")
	}
}

func TestProjectRegistryConcurrentRegistrationsRetainBothProjects(t *testing.T) {
	home := t.TempDir()
	p1, p2 := t.TempDir(), t.TempDir()
	done := make(chan error, 2)
	for _, folder := range []string{p1, p2} {
		go func() {
			_, err := NewProjectRegistry(home).Add(context.Background(), ProjectRequest{Action: "open", Path: folder})
			done <- err
		}()
	}
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	list, err := NewProjectRegistry(home).List()
	if err != nil || len(list) != 2 || list[0].ID == list[1].ID {
		t.Fatalf("project list = %+v, %v", list, err)
	}
}
