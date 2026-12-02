package providers

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestProjectWorkUsesTrustedDeliveryAndConfinedInput(t *testing.T) {
	project, snapshot := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(project, ".active-stack"), 0700); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		".active-stack/team.json":     `{"size":2,"names_versioned":true,"tracking":"local","members":[{"id":"m1","name":"Ana","github":"ana-dev"}]}`,
		".active-stack/me.local.json": `{"id":"m1"}`,
		"CHANGES.md":                  "| Ficha | Resultado | Responsable | Estado | Depende de |\n| [R-01](knowledge-base/entrega/R-01.md) | Trabajo | Ana | pendiente | R-02, #42@abcdef0 |\n",
		"team.py":                     "raise RuntimeError('project code must not execute')",
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(project, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(project)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := prepareProjectWork(root, snapshot); err != nil {
		t.Fatal(err)
	}
	out := ProjectWork{}
	if err := projectPython(context.Background(), snapshot, "", &out); err != nil {
		t.Fatal(err)
	}
	if out.Python == "missing" {
		t.Skip("Python 3.8+ absent")
	}
	var data struct {
		OK     bool   `json:"ok"`
		Me     string `json:"me"`
		Fichas []struct {
			ID           string
			Dependencies []string `json:"dependencies"`
		} `json:"fichas"`
	}
	if err := json.Unmarshal(out.Identity, &data); err != nil || !data.OK || data.Me != "m1" || len(data.Fichas) != 1 ||
		data.Fichas[0].ID != "R-01" || !slices.Equal(data.Fichas[0].Dependencies, []string{"R-02", "#42@abcdef0"}) {
		t.Fatalf("delivery reply %s, Python %s, error %v", out.Identity, out.Python, err)
	}
}

func TestProjectWorkStagesOnlyExplicitFieldsFromFicha(t *testing.T) {
	project, snapshot := t.TempDir(), t.TempDir()
	name := "knowledge-base/entrega/R-01.md"
	fixtureFile(t, filepath.Join(project, name), "# Trabajo\n\n- **Modo:** ODD\n- **Depende de:** R-02\n- fixture-secret\n")
	root, err := os.OpenRoot(project)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := prepareProjectWork(root, snapshot); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(snapshot, name))
	if err != nil || !strings.Contains(string(data), "**Modo:** ODD") ||
		!strings.Contains(string(data), "**Depende de:** R-02") || strings.Contains(string(data), "fixture-secret") {
		t.Fatalf("staged ficha: %q, %v", data, err)
	}
}

func TestProjectWorkRecognizesOnlyGitHubRepositoryOrigins(t *testing.T) {
	for remote, expected := range map[string]string{
		"https://github.com/Owner/project.git":         "Owner/project",
		"git@github.com:Owner/project.git":             "Owner/project",
		"ssh://git@github.com/Owner/project":           "Owner/project",
		"https://token@github.com/Owner/project":       "",
		"https://github.com.example.com/Owner/project": "",
		"https://github.com/Owner/project/subdir":      "",
	} {
		var actual string
		if match := githubRemote.FindStringSubmatch(remote); len(match) == 2 {
			actual = match[1]
		}
		if actual != expected {
			t.Errorf("origin %q mapped to %q, expected %q", remote, actual, expected)
		}
	}
}

func TestProjectWorkRecognizesConfinedGitfile(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if projectHasLinkedReviewMetadata(root) {
		t.Fatal("missing Git metadata must not look linked")
	}
	// The target need not exist. Detection reads only the file in the project.
	if err := root.WriteFile(".git", []byte("gitdir: ../external/.git/worktrees/fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	var work ProjectWork
	projectGitHub(context.Background(), root, dir, &work)
	if !work.LinkedGitMetadata || work.GitHub != "missing" || len(work.Reviews) != 0 {
		t.Fatalf("expected known linked metadata and missing GitHub CLI, got %+v", work)
	}
	if err := root.WriteFile(".git", []byte("gitdir: \n"), 0600); err != nil {
		t.Fatal(err)
	}
	if projectHasLinkedReviewMetadata(root) {
		t.Fatal("empty Git target must not look linked")
	}
}
