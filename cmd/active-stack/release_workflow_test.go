package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// onlyPushedTag es la única condición con la que un job puede publicar. Una
// corrida manual también puede elegir un tag, así que mirar github.ref no basta.
const onlyPushedTag = "github.event_name == 'push' && startsWith(github.ref, 'refs/tags/v')"

type releaseWorkflow struct {
	Permissions any                   `yaml:"permissions"`
	Jobs        map[string]releaseJob `yaml:"jobs"`
}

type releaseJob struct {
	If          string        `yaml:"if"`
	Uses        string        `yaml:"uses"`
	Needs       any           `yaml:"needs"`
	Optional    any           `yaml:"continue-on-error"`
	Permissions any           `yaml:"permissions"`
	Steps       []releaseStep `yaml:"steps"`
}

type releaseStep struct {
	ID   string            `yaml:"id"`
	Name string            `yaml:"name"`
	Uses string            `yaml:"uses"`
	Run  string            `yaml:"run"`
	Env  map[string]string `yaml:"env"`

	Dir      string `yaml:"working-directory"`
	Optional any    `yaml:"continue-on-error"`
}

func loadReleaseWorkflow(t *testing.T) releaseWorkflow { return loadWorkflow(t, "release.yml") }

func loadWorkflow(t *testing.T, file string) releaseWorkflow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", file))
	if err != nil {
		t.Fatal(err)
	}
	var w releaseWorkflow
	if err := yaml.Unmarshal(data, &w); err != nil {
		t.Fatal(err)
	}
	if len(w.Jobs) == 0 {
		t.Fatalf("%s no tiene jobs", file)
	}
	return w
}

// canWrite informa si los permisos dejan escribir algo. Sin permisos declarados
// manda la configuración del repositorio, que puede ser de escritura.
func canWrite(permissions any) bool {
	switch p := permissions.(type) {
	case map[string]any:
		for _, level := range p {
			if level == "write" {
				return true
			}
		}
		return false
	case string:
		return p != "read-all"
	}
	return true
}

func publishes(step releaseStep) bool {
	return strings.Contains(step.Run, "gh release") ||
		strings.Contains(step.Run, "gh api") ||
		strings.Contains(step.Uses, "release")
}

func TestReleaseWorkflow_OnlyAPushedTagPublishes(t *testing.T) {
	w := loadReleaseWorkflow(t)
	if canWrite(w.Permissions) {
		t.Error("los permisos generales de release.yml deben ser de solo lectura")
	}
	publishers := 0
	for name, job := range w.Jobs {
		permissions := job.Permissions
		if permissions == nil {
			permissions = w.Permissions
		}
		publisher := false
		for _, step := range job.Steps {
			publisher = publisher || publishes(step)
		}
		if publisher {
			publishers++
		}
		if (publisher || canWrite(permissions)) && job.If != onlyPushedTag {
			t.Errorf("el job %q puede publicar con if: %q; quiero %q", name, job.If, onlyPushedTag)
		}
	}
	if publishers != 1 {
		t.Errorf("jobs que publican = %d, quiero 1", publishers)
	}
}

// Una expresión dentro de run se pega en el script antes de ejecutarlo: un texto
// con comillas se ejecuta como código. Los datos entran por env.
func TestReleaseWorkflow_ScriptsTakeDataFromEnv(t *testing.T) {
	for name, job := range loadReleaseWorkflow(t).Jobs {
		for _, step := range job.Steps {
			if strings.Contains(step.Run, "${{") {
				t.Errorf("job %q, paso %q: usa una expresión dentro de run", name, step.Name)
			}
		}
	}
}

// Ejecuta el paso real de release.yml que deriva la versión.
func TestReleaseWorkflow_Version(t *testing.T) {
	shell, err := exec.LookPath("pwsh")
	if err != nil {
		if shell, err = exec.LookPath("powershell"); err != nil {
			t.Skip("PowerShell no está disponible")
		}
	}
	var step releaseStep
	for _, job := range loadReleaseWorkflow(t).Jobs {
		for _, s := range job.Steps {
			if s.ID == "ver" {
				step = s
			}
		}
	}
	if _, ok := step.Env["RAW_VERSION"]; !ok {
		t.Fatal("el paso ver no recibe la versión en RAW_VERSION")
	}
	// Con BOM, Windows PowerShell también lo lee como UTF-8.
	script := filepath.Join(t.TempDir(), "ver.ps1")
	body := "\ufeff$ErrorActionPreference = 'stop'\n" + step.Run
	if err := os.WriteFile(script, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct{ raw, wix, tag string }{
		{"v0.9.3", "0.9.3.0", "v0.9.3"},
		{"0.1.0", "0.1.0.0", "v0.1.0"},
		{"v1.2.3.4", "1.2.3.4", "v1.2.3.4"},
		{raw: ""},
		{raw: "1.2"},
		{raw: "1.2.3.4.5"},
		{raw: "vv1.2.3"},
		{raw: "1.2.x"},
		{raw: "1.2.3-rc1"},
		{raw: "1.2.3\n"},
		{raw: "1.2.3\nwix=9.9.9.9"},
		{raw: "1.2.3'; Write-Host hola; '"},
	} {
		t.Run(tt.raw, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "output")
			cmd := exec.Command(shell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", script)
			cmd.Env = append(os.Environ(), "RAW_VERSION="+tt.raw, "GITHUB_OUTPUT="+output)
			log, err := cmd.CombinedOutput()
			if tt.wix == "" {
				if err == nil {
					t.Fatalf("aceptó %q:\n%s", tt.raw, log)
				}
				if _, err := os.Stat(output); err == nil {
					t.Errorf("escribió la salida con una versión inválida")
				}
				return
			}
			if err != nil {
				t.Fatalf("rechazó %q: %v\n%s", tt.raw, err, log)
			}
			got, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			want := "wix=" + tt.wix + "\ntag=" + tt.tag
			if text := strings.TrimSpace(strings.ReplaceAll(string(got), "\r\n", "\n")); text != want {
				t.Errorf("salida = %q, quiero %q", text, want)
			}
		})
	}
}

const sharedTests = "./.github/workflows/tests.yml"

// requireTests comprueba que el job no termina bien si las pruebas fallan.
func requireTests(t *testing.T, file, job string) {
	t.Helper()
	w := loadWorkflow(t, file)
	tests := ""
	for name, j := range w.Jobs {
		if j.Uses == sharedTests {
			tests = name
			if j.If != "" || j.Optional != nil {
				t.Errorf("%s: el job %q no puede ser condicional ni opcional", file, name)
			}
		}
	}
	if tests == "" {
		t.Fatalf("%s no usa %s", file, sharedTests)
	}
	needs, _ := w.Jobs[job].Needs.([]any)
	if !slices.Contains(needs, any(tests)) {
		t.Errorf("%s: el job %q no espera a %q (needs: %v)", file, job, tests, needs)
	}
}

// publish no usa always(): si un job de needs falla, no corre.
func TestReleaseWorkflow_PublishWaitsForTheTests(t *testing.T) {
	requireTests(t, "release.yml", "publish")
	needs, _ := loadReleaseWorkflow(t).Jobs["publish"].Needs.([]any)
	if !slices.Contains(needs, any("build")) {
		t.Errorf("publish no espera a build (needs: %v)", needs)
	}
}

// required corre siempre, así que tiene que mirar el resultado de las pruebas.
func TestPullRequestWorkflow_RequiresTheTests(t *testing.T) {
	requireTests(t, "ci-pr.yml", "required")
	for _, step := range loadWorkflow(t, "ci-pr.yml").Jobs["required"].Steps {
		if step.Env["TESTS_RESULT"] == "${{ needs.tests.result }}" &&
			strings.Contains(step.Run, `test "$TESTS_RESULT" = success`) {
			return
		}
	}
	t.Error("required no comprueba el resultado de las pruebas")
}

func TestSharedTests_RunEverySuite(t *testing.T) {
	var ran strings.Builder
	for name, job := range loadWorkflow(t, "tests.yml").Jobs {
		if job.If != "" || job.Optional != nil {
			t.Errorf("el job %q no puede ser condicional ni opcional", name)
		}
		for _, step := range job.Steps {
			if step.Optional != nil {
				t.Errorf("job %q, paso %q: no puede ser opcional", name, step.Name)
			}
			if step.Run != "" {
				ran.WriteString(step.Dir + ": " + step.Run + "\n")
			}
		}
	}

	root := filepath.Join("..", "..")
	want := []string{"go test ./...", "go vet ./...", "bash e2e/e2e_test.sh"}
	skills, err := filepath.Glob(filepath.Join(root, "assets", "skills", "*", "test_*.py"))
	if err != nil {
		t.Fatal(err)
	}
	projects, err := filepath.Glob(filepath.Join(root, "installer", "windows", "ui", "*.Tests", "*.csproj"))
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) == 0 || len(projects) == 0 {
		t.Fatalf("no encontré las pruebas: %d de Python, %d proyectos de C#", len(skills), len(projects))
	}
	for _, file := range skills {
		want = append(want, "assets/skills/"+filepath.Base(filepath.Dir(file))+": python -B -m unittest discover")
	}
	for _, file := range projects {
		want = append(want, "dotnet test installer/windows/ui/"+filepath.Base(filepath.Dir(file)))
	}
	slices.Sort(want)
	for _, suite := range slices.Compact(want) {
		if !strings.Contains(ran.String(), suite) {
			t.Errorf("tests.yml no corre %q", suite)
		}
	}
}
