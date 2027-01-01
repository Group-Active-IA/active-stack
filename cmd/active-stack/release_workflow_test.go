package main

import (
	"os"
	"os/exec"
	"path/filepath"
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
	Permissions any           `yaml:"permissions"`
	Steps       []releaseStep `yaml:"steps"`
}

type releaseStep struct {
	ID   string            `yaml:"id"`
	Name string            `yaml:"name"`
	Uses string            `yaml:"uses"`
	Run  string            `yaml:"run"`
	Env  map[string]string `yaml:"env"`
}

func loadReleaseWorkflow(t *testing.T) releaseWorkflow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var w releaseWorkflow
	if err := yaml.Unmarshal(data, &w); err != nil {
		t.Fatal(err)
	}
	if len(w.Jobs) == 0 {
		t.Fatal("release.yml no tiene jobs")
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
