package skill_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/Group-Active-IA/active-stack/internal/harness/skill"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

func TestActiveUIRefusesForeignAndEditedSkills(t *testing.T) {
	home := t.TempDir()
	skills := filepath.Join(home, "skills")
	dir := filepath.Join(skills, "active-ui")
	dest := filepath.Join(dir, "SKILL.md")
	h := makeHarness("active-ui", "embed", "", false)
	a := []skill.AgentAdapter{fakeAdapter{agent: model.AgentCodex, skillsDir: skills}}
	ins := skill.NewInstaller(nil, fstest.MapFS{"skills/active-ui/SKILL.md": {Data: []byte("# bundled")}})
	install := func() ([]skill.Result, error) {
		return ins.Install(context.Background(), h, a, home, filepath.Join(home, "backup"))
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte("# personal"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := install(); err == nil {
		t.Fatal("install accepted an unowned skill of the same name")
	}
	assertSkillContent(t, dest, "# personal")
	if err := os.Remove(dest); err != nil {
		t.Fatal(err)
	}
	if _, err := install(); err != nil {
		t.Fatal(err)
	}
	results, err := install()
	if err != nil || len(results) != 1 || !results[0].AlreadyInstalled {
		t.Fatalf("idempotent install = %v, %v", results, err)
	}
	managed, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	edited := string(managed) + "\nuser edit"
	if err := os.WriteFile(dest, []byte(edited), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := install(); err == nil {
		t.Fatal("install accepted a user-edited owned skill")
	}
	assertSkillContent(t, dest, edited)
}

func assertSkillContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("%s = %q, %v, want %q", path, got, err, want)
	}
}

func TestActiveUIDoesNotFollowLinkedSkillDirectory(t *testing.T) {
	home := t.TempDir()
	skills := filepath.Join(home, "skills")
	if err := os.Mkdir(skills, 0755); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	foreign := filepath.Join(other, "SKILL.md")
	if err := os.WriteFile(foreign, []byte("# foreign"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, filepath.Join(skills, "active-ui")); err != nil {
		t.Skipf("cannot create directory symlinks: %v", err)
	}
	h := makeHarness("active-ui", "embed", "", false)
	adapters := []skill.AgentAdapter{fakeAdapter{agent: model.AgentCodex, skillsDir: skills}}
	ins := skill.NewInstaller(nil, fstest.MapFS{"skills/active-ui/SKILL.md": {Data: []byte("# bundled")}})
	if _, err := ins.Install(context.Background(), h, adapters, home, filepath.Join(home, "backup")); err == nil {
		t.Fatal("install accepted a linked skill directory")
	}
	if _, err := skill.RemoveActiveUI(h, adapters, home, filepath.Join(home, "backup")); err != nil {
		t.Fatal(err)
	}
	assertSkillContent(t, foreign, "# foreign")
}

func TestActiveUIRollbackPreservesAReplacedDirectory(t *testing.T) {
	home := t.TempDir()
	skills := filepath.Join(home, "skills")
	h := makeHarness("active-ui", "embed", "", false)
	adapters := []skill.AgentAdapter{fakeAdapter{agent: model.AgentCodex, skillsDir: skills}}
	ins := skill.NewInstaller(nil, fstest.MapFS{"skills/active-ui/SKILL.md": {Data: []byte("# bundled")}})
	results, undo, err := ins.InstallActiveUI(h, adapters, home, filepath.Join(home, "backup"))
	if err != nil {
		t.Fatal(err)
	}
	dir := results[0].SkillPath
	doc := filepath.Join(dir, "SKILL.md")
	current, err := os.ReadFile(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(dir, dir+"-old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(doc, current, 0644); err != nil {
		t.Fatal(err)
	}
	if err := undo(); err == nil {
		t.Fatal("rollback accepted a replaced skill directory")
	}
	assertSkillContent(t, doc, string(current))
}
