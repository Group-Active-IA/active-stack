// Package headless (internal test) — goldens de caracterizacion del contrato de
// Windows y del texto de terminal (change gui-capa-compartida, GUI-03, grupos 1
// y 2). Son pruebas de REFACTOR: se generaron contra el codigo de produccion SIN
// tocar y fijan, byte a byte, lo que hoy ven el instalador de Windows y la TUI.
// Despues de mover codigo a internal/app tienen que seguir pasando sin editarse.
//
// Se regeneran SOLO con una razon documentada (nunca para "hacer pasar" una
// prueba):
//
//	go test ./cmd/active-stack/headless -run TestContract -update
//
// Que se normaliza (y nada mas):
//   - el valor de "timestamp" (RFC3339 UTC) -> <TS>;
//   - el HomeDir y el ProjectRoot temporales de cada prueba -> <HOME> y <PROJECT>,
//     en su forma cruda, escapada por JSON y escapada dos veces (el %q de un
//     mensaje dentro de un JSON);
//   - los separadores de la cola de una ruta que sigue a <HOME> o <PROJECT>
//     (manifest_path y los mensajes que citan una ruta) -> "/", para que el
//     golden sea el mismo en Windows y en Linux.
//
// Que NO se normaliza, y por lo tanto se compara literalmente: orden de
// campos, espacios, escape de caracteres (incluido el escape HTML de
// json.Encoder), null frente a [], el salto de linea final, los glifos
// → ✓ ✗ ⚠ ↩ y el orden de las lineas. Los separadores del resto del texto, el
// idioma y el codigo de salida tampoco se tocan (el codigo de salida se afirma
// en cada prueba). La zona horaria se FIJA a UTC mientras corre cada prueba
// (display_label usa time.Local); es una entrada controlada, no una mascara.
//
// "detect" se fija en tres piezas porque RunWindowsDetect llama al system.Detect
// real (git, curl, npm de la maquina) y no tiene costura:
//  1. golden de forma de la corrida real, con enmascarados SOLO los valores de
//     dependencias que dependen de la maquina (dependencies.dependencies,
//     all_present, missing_required, missing_optional);
//  2. detected_agents con carpetas de configuracion y registro falsos (sale en
//     la misma captura de la pieza 1, que conserva ese valor literal);
//  3. el bloque dependencies mediante toWindowsDependenciesResponse con un
//     reporte fijo (listas nil, vacias y con valores).
//
// .gitattributes fija eol=lf para *.golden, de modo que Git no convierte los
// saltos de linea a CRLF en Windows.
package headless

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	extinstaller "github.com/Group-Active-IA/active-stack/internal/harness/external"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/system"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
)

// updateContractGolden regenera los goldens. Ver el encabezado.
var updateContractGolden = flag.Bool("update", false, "regenerate testdata/contract goldens (only with a documented reason)")

const contractGoldenDir = "testdata/contract"

// ── Normalizacion ────────────────────────────────────────────────────────────

var contractTimestampRE = regexp.MustCompile(`"timestamp":"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z"`)

// contractPaths son las rutas temporales de una prueba que se enmascaran.
type contractPaths struct {
	home    string
	project string
}

// contractPathForms devuelve las formas en que una ruta puede aparecer en una
// salida: cruda, escapada por JSON, escapada dos veces (un %q citado dentro de
// un JSON) y con barras normales; de la mas larga a la mas corta.
func contractPathForms(p string) []string {
	if p == "" {
		return nil
	}
	once := strings.ReplaceAll(p, `\`, `\\`)
	twice := strings.ReplaceAll(once, `\`, `\\`)
	forms := []string{twice, once, filepath.ToSlash(p), p}
	seen := map[string]bool{}
	out := make([]string, 0, len(forms))
	for _, f := range forms {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return out
}

// contractNormalizeTail lleva a "/" los separadores de la cola de una ruta que
// sigue a un marcador (<HOME> o <PROJECT>). Solo toca una cola formada por
// separadores y segmentos [A-Za-z0-9._-]; un "\n" o un "\"" de JSON que sigue a
// la ruta no es un separador.
func contractNormalizeTail(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		marker := ""
		for _, m := range []string{"<HOME>", "<PROJECT>"} {
			if strings.HasPrefix(s[i:], m) {
				marker = m
				break
			}
		}
		if marker == "" {
			b.WriteByte(s[i])
			i++
			continue
		}
		b.WriteString(marker)
		i += len(marker)
		for {
			j := i
			if j < len(s) && s[j] == '/' {
				j++
			} else {
				k := j
				for k < len(s) && s[k] == '\\' {
					k++
				}
				n := k - j
				if n == 0 || n > 4 {
					break
				}
				if n == 1 && k < len(s) && strings.ContainsRune(`nrtubf"`, rune(s[k])) {
					break
				}
				j = k
			}
			segEnd := j
			for segEnd < len(s) && isContractSegmentByte(s[segEnd]) {
				segEnd++
			}
			if segEnd == j {
				break
			}
			b.WriteByte('/')
			b.WriteString(s[j:segEnd])
			i = segEnd
		}
	}
	return b.String()
}

func isContractSegmentByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '_' || c == '-'
}

// normalize aplica SOLO las tres normalizaciones del encabezado.
func (p contractPaths) normalize(s string) string {
	for _, f := range contractPathForms(p.home) {
		s = strings.ReplaceAll(s, f, "<HOME>")
	}
	for _, f := range contractPathForms(p.project) {
		s = strings.ReplaceAll(s, f, "<PROJECT>")
	}
	s = contractTimestampRE.ReplaceAllString(s, `"timestamp":"<TS>"`)
	return contractNormalizeTail(s)
}

// assertContractGolden compara got con testdata/contract/<name>.golden, o lo
// reescribe con -update.
func assertContractGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join(contractGoldenDir, name+".golden")
	if *updateContractGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("golden %s missing (generate it once with -update on UNMODIFIED production code): %v", path, err)
	}
	if string(want) != got {
		t.Errorf("output differs from golden %s\n--- want (golden)\n%s\n--- got\n%s", path, want, got)
	}
}

// pinUTC fija time.Local a UTC mientras corre la prueba (display_label de un
// backup usa la hora local) y lo restaura al terminar.
func pinUTC(t *testing.T) {
	t.Helper()
	old := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = old })
}

func TestContractNormalizer(t *testing.T) {
	winHome := `C:\Users\dev\AppData\Local\Temp\TestX\001`
	winProj := `C:\Users\dev\AppData\Local\Temp\TestX\002`
	nixHome := `/tmp/TestX/001`
	nixProj := `/tmp/TestX/002`

	winOnce := strings.ReplaceAll(winHome, `\`, `\\`)
	winTwice := strings.ReplaceAll(winOnce, `\`, `\\`)

	win := contractPaths{home: winHome, project: winProj}
	nix := contractPaths{home: nixHome, project: nixProj}

	cases := []struct {
		name     string
		win, nix string
		want     string
	}{
		{
			name: "manifest_path en JSON",
			win:  `{"manifest_path":"` + winOnce + `\\.active-stack\\backups\\install\\manifest.json","id":"install"}`,
			nix:  `{"manifest_path":"` + nixHome + `/.active-stack/backups/install/manifest.json","id":"install"}`,
			want: `{"manifest_path":"<HOME>/.active-stack/backups/install/manifest.json","id":"install"}`,
		},
		{
			name: "ruta citada con %q dentro de un JSON",
			win:  `"message":"list backups: unmarshal manifest \"` + winTwice + `\\\\.active-stack\\\\backups\\\\install\\\\manifest.json\": boom"`,
			nix:  `"message":"list backups: unmarshal manifest \"` + nixHome + `/.active-stack/backups/install/manifest.json\": boom"`,
			want: `"message":"list backups: unmarshal manifest \"<HOME>/.active-stack/backups/install/manifest.json\": boom"`,
		},
		{
			name: "ruta cruda en texto de terminal y proyecto",
			win:  "wrote " + winProj + `\skills\x.md` + " and " + winHome + "/CLAUDE.md",
			nix:  "wrote " + nixProj + "/skills/x.md" + " and " + nixHome + "/CLAUDE.md",
			want: "wrote <PROJECT>/skills/x.md and <HOME>/CLAUDE.md",
		},
		{
			name: "un escape de JSON tras la ruta no es un separador",
			win:  `"details":"` + winOnce + `\nnext line"`,
			nix:  `"details":"` + nixHome + `\nnext line"`,
			want: `"details":"<HOME>\nnext line"`,
		},
		{
			name: "timestamp RFC3339 enmascarado; otro valor no",
			win:  `{"type":"x","timestamp":"2026-11-30T20:21:55Z"}` + "\n" + `{"timestamp":"ayer"}`,
			nix:  `{"type":"x","timestamp":"2026-11-30T20:21:55Z"}` + "\n" + `{"timestamp":"ayer"}`,
			want: `{"type":"x","timestamp":"<TS>"}` + "\n" + `{"timestamp":"ayer"}`,
		},
		{
			name: "no se enmascara de mas: espacios, orden, null y []",
			win:  `{"b": null,  "a":[] }` + "\r\n",
			nix:  `{"b": null,  "a":[] }` + "\r\n",
			want: `{"b": null,  "a":[] }` + "\r\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := win.normalize(tc.win); got != tc.want {
				t.Errorf("windows input:\n got  %q\n want %q", got, tc.want)
			}
			if got := nix.normalize(tc.nix); got != tc.want {
				t.Errorf("linux input:\n got  %q\n want %q", got, tc.want)
			}
		})
	}
}

// ── Falsos compartidos ───────────────────────────────────────────────────────

type contractCatalog struct{ harnesses []model.Harness }

func (c *contractCatalog) ByID(id string) (model.Harness, bool) {
	for _, h := range c.harnesses {
		if h.ID == id {
			return h, true
		}
	}
	return model.Harness{}, false
}
func (c *contractCatalog) ForMode(m model.InstallMode) []model.Harness {
	var out []model.Harness
	for _, h := range c.harnesses {
		if h.InMode(m) {
			out = append(out, h)
		}
	}
	return out
}
func (c *contractCatalog) ForAgent(a model.Agent) []model.Harness {
	var out []model.Harness
	for _, h := range c.harnesses {
		if h.SupportsAgent(a) {
			out = append(out, h)
		}
	}
	return out
}
func (c *contractCatalog) AllHarnesses() []model.Harness { return c.harnesses }

type contractAdapter struct{ agent model.Agent }

func (a contractAdapter) Agent() model.Agent               { return a.agent }
func (a contractAdapter) InstructionsPath(d string) string { return d + "/CLAUDE.md" }
func (a contractAdapter) SkillsDir(d string) string        { return d + "/skills" }
func (a contractAdapter) CommandsDir(d string) string      { return d + "/commands" }
func (a contractAdapter) SettingsPath(d string) string     { return d + "/settings.json" }
func (a contractAdapter) MCPConfigPath(d, s string) string { return d + "/mcp/" + s + ".json" }
func (a contractAdapter) MCPStrategy() extinstaller.MCPStrategy {
	return extinstaller.StrategySeparateFile
}
func (a contractAdapter) VariantKey() string { return string(a.agent) }
func (a contractAdapter) ConfigDelivery() model.ConfigDelivery {
	return model.ConfigDeliveryInstructions
}
func (a contractAdapter) PathsFor(base string, _ model.InstallTarget) model.AgentPaths {
	return model.AgentPaths{
		InstructionsPath: base + "/CLAUDE.md",
		SkillsDir:        base + "/skills",
		SettingsPath:     base + "/settings.json",
		CommandsDir:      base + "/commands",
	}.WithMCPConfigFn(func(s string) string { return base + "/mcp/" + s + ".json" })
}

type contractRegistry struct {
	adapters map[model.Agent]install.AgentAdapter
}

func (r *contractRegistry) Get(agent model.Agent) (install.AgentAdapter, bool) {
	a, ok := r.adapters[agent]
	return a, ok
}

func contractRegistryFor(agents ...model.Agent) *contractRegistry {
	r := &contractRegistry{adapters: map[model.Agent]install.AgentAdapter{}}
	for _, a := range agents {
		r.adapters[a] = contractAdapter{agent: a}
	}
	return r
}

// contractOptionsCatalog es un catalogo FIJO que recorre cada rama de
// RunWindowsOptions: el forzado (permissions), descripcion localizada y con
// respaldo a "en", respaldo por tipo (external, config, skill) y generico,
// un arnes acotado a un agente, uno solo de Full, uno que solo aparece en
// Custom y un id duplicado (deduplicado). Un catalogo real cambiaria con cada
// sincronizacion de main.
func contractOptionsCatalog() *contractCatalog {
	liteFull := []model.InstallMode{model.ModeLite, model.ModeFull}
	return &contractCatalog{harnesses: []model.Harness{
		{ID: "permissions", Name: "Permissions", Type: model.HarnessConfig, InstallModes: liteFull,
			LongDescription: model.LocalizedText{"en": "Security-first permission tiers.", "es": "Niveles de permisos con seguridad primero."}},
		{ID: "engram", Name: "Engram", Type: model.HarnessExternal, InstallModes: liteFull,
			Description:     model.LocalizedText{"en": "Persistent memory", "es": "Memoria persistente"},
			LongDescription: model.LocalizedText{"en": "Long: persistent memory.", "es": "Larga: memoria persistente."}},
		{ID: "sdd-orchestrator", Name: "SDD Orchestrator", Type: model.HarnessConfig, InstallModes: []model.InstallMode{model.ModeFull},
			Description: model.LocalizedText{"en": "Only English text"}},
		{ID: "design-mockups", Name: "Design Mockups", Type: model.HarnessConfig},
		{ID: "claude-only-skill", Name: "Claude Only Skill", Type: model.HarnessSkill, InstallModes: liteFull,
			Agents: []model.Agent{model.AgentClaude}},
		{ID: "plain-external", Name: "Plain External", Type: model.HarnessExternal},
		{ID: "slash-command", Name: "Slash Command", Type: model.HarnessCommand, InstallModes: []model.InstallMode{model.ModeFull}},
		{ID: "engram", Name: "Engram (duplicate id)", Type: model.HarnessExternal, InstallModes: liteFull},
	}}
}

func encodeContractOptions(t *testing.T, cat install.Catalog, agents []model.Agent, lang i18n.Lang) string {
	t.Helper()
	var out bytes.Buffer
	if err := RunWindowsOptions(cat, agents, lang, &out); err != nil {
		t.Fatalf("RunWindowsOptions: %v", err)
	}
	return out.String()
}

// ── 1.3 options y uninstall-options ──────────────────────────────────────────

func TestContractWindowsOptions(t *testing.T) {
	cat := contractOptionsCatalog()
	cases := []struct {
		name   string
		agents []model.Agent
	}{
		{"one_agent", []model.Agent{model.AgentClaude}},
		{"many_agents", []model.Agent{model.AgentClaude, model.AgentOpenCode, model.AgentGemini}},
		{"with_codex", []model.Agent{model.AgentClaude, model.AgentCodex}},
		{"opencode_only", []model.Agent{model.AgentOpenCode}},
	}
	for _, tc := range cases {
		for _, lang := range []i18n.Lang{i18n.LangEN, i18n.LangES} {
			t.Run(tc.name+"_"+string(lang), func(t *testing.T) {
				got := encodeContractOptions(t, cat, tc.agents, lang)
				assertContractGolden(t, "options_"+tc.name+"_"+string(lang), got)
			})
		}
	}
}

// mkContractDirs crea carpetas (y archivos si el nombre termina en "!") bajo home.
func mkContractDirs(t *testing.T, home string, rel ...string) {
	t.Helper()
	for _, r := range rel {
		if strings.HasSuffix(r, "!") {
			p := filepath.Join(home, filepath.FromSlash(strings.TrimSuffix(r, "!")))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte("not a directory"), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Join(home, filepath.FromSlash(r)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestContractWindowsUninstallOptions(t *testing.T) {
	for _, lang := range []i18n.Lang{i18n.LangEN, i18n.LangES} {
		t.Run("agent_without_adapter_"+string(lang), func(t *testing.T) {
			home := t.TempDir()
			// claude (con adaptador) y codex (detectado, SIN adaptador: se filtra).
			mkContractDirs(t, home, ".claude", ".codex")
			var out bytes.Buffer
			if err := RunWindowsUninstallOptions(home, contractRegistryFor(model.AgentClaude), lang, &out); err != nil {
				t.Fatal(err)
			}
			assertContractGolden(t, "uninstall_options_filtered_"+string(lang), contractPaths{home: home}.normalize(out.String()))
		})
	}
	t.Run("nothing_detected_en", func(t *testing.T) {
		var out bytes.Buffer
		if err := RunWindowsUninstallOptions(t.TempDir(), contractRegistryFor(model.AgentClaude), i18n.LangEN, &out); err != nil {
			t.Fatal(err)
		}
		assertContractGolden(t, "uninstall_options_empty_en", out.String())
	})
}

// ── 1.4 starters list y backups list ─────────────────────────────────────────

type contractStarterCatalog struct {
	starters      []model.Starter
	harnessesByID map[string][]model.Harness
	mcpsByID      map[string][]model.MCP
	allHarnesses  []model.Harness
}

func (f *contractStarterCatalog) StarterByID(id string) (model.Starter, bool) {
	for _, s := range f.starters {
		if s.ID == id {
			return s, true
		}
	}
	return model.Starter{}, false
}
func (f *contractStarterCatalog) AllStarters() []model.Starter { return f.starters }
func (f *contractStarterCatalog) ResolveStarter(id string) ([]model.Harness, error) {
	h, ok := f.harnessesByID[id]
	if !ok {
		return nil, fmt.Errorf("contract catalog: starter %q not found", id)
	}
	return h, nil
}
func (f *contractStarterCatalog) ResolveStarterMCPs(id string) ([]model.MCP, error) {
	return f.mcpsByID[id], nil
}
func (f *contractStarterCatalog) ByID(id string) (model.Harness, bool) {
	for _, h := range f.allHarnesses {
		if h.ID == id {
			return h, true
		}
	}
	return model.Harness{}, false
}
func (f *contractStarterCatalog) ForMode(m model.InstallMode) []model.Harness {
	var out []model.Harness
	for _, h := range f.allHarnesses {
		if h.InMode(m) {
			out = append(out, h)
		}
	}
	return out
}
func (f *contractStarterCatalog) ForAgent(a model.Agent) []model.Harness {
	var out []model.Harness
	for _, h := range f.allHarnesses {
		if h.SupportsAgent(a) {
			out = append(out, h)
		}
	}
	return out
}
func (f *contractStarterCatalog) AllHarnesses() []model.Harness { return f.allHarnesses }

func contractStarters() *contractStarterCatalog {
	liteFull := []model.InstallMode{model.ModeLite, model.ModeFull}
	harnessA := model.Harness{ID: "harness-a", Name: "Harness A", Type: model.HarnessExternal, External: &model.External{Method: "npm"}, InstallModes: liteFull}
	harnessB := model.Harness{ID: "harness-b", Name: "Harness B", Type: model.HarnessExternal, External: &model.External{Method: "npm"}, InstallModes: liteFull}
	return &contractStarterCatalog{
		starters: []model.Starter{
			{
				ID: "alpha", Name: "Alpha",
				Description:     model.LocalizedText{"es": "Primer starter", "en": "First starter"},
				LongDescription: model.LocalizedText{"es": "Descripción larga <del> primer & starter.", "en": "Long description of the first <b>starter</b> & more."},
				Includes:        []string{"beta"},
			},
			{
				// Sin Includes (nil) y solo con descripcion en ingles: debe salir [] y caer a "en".
				ID: "beta", Name: "Beta",
				Description:     model.LocalizedText{"en": "Second starter"},
				LongDescription: model.LocalizedText{"en": "Long description of the second starter."},
			},
		},
		harnessesByID: map[string][]model.Harness{"alpha": {harnessA, harnessB}, "beta": {harnessB}},
		mcpsByID: map[string][]model.MCP{
			"alpha": {{Name: "mcp-1", Command: "cmd1"}, {Name: "mcp-2", Command: "cmd2"}},
			"beta":  {{Name: "mcp-1", Command: "cmd1"}},
		},
		allHarnesses: []model.Harness{harnessA, harnessB},
	}
}

func TestContractWindowsStartersList(t *testing.T) {
	for _, lang := range []i18n.Lang{i18n.LangEN, i18n.LangES} {
		t.Run("with_starters_"+string(lang), func(t *testing.T) {
			var out bytes.Buffer
			if err := RunWindowsStartersList(contractStarters(), lang, &out); err != nil {
				t.Fatal(err)
			}
			assertContractGolden(t, "starters_list_two_"+string(lang), out.String())
		})
		t.Run("without_starters_"+string(lang), func(t *testing.T) {
			var out bytes.Buffer
			if err := RunWindowsStartersList(&contractStarterCatalog{}, lang, &out); err != nil {
				t.Fatal(err)
			}
			assertContractGolden(t, "starters_list_none_"+string(lang), out.String())
		})
	}
}

// fabricateContractSlot escribe <home>/.active-stack/backups/<slot>/manifest.json
// con la API publica de backup, con ID == slot (la forma real del snapshotter).
func fabricateContractSlot(t *testing.T, home, slot string, m backup.Manifest) backup.Manifest {
	t.Helper()
	root := filepath.Join(home, ".active-stack", "backups", slot)
	m.ID = slot
	m.RootDir = root
	if err := backup.WriteManifest(filepath.Join(root, backup.ManifestFilename), m); err != nil {
		t.Fatal(err)
	}
	return m
}

func contractSlotManifests() (install, uninstall backup.Manifest) {
	created := time.Date(2026, 3, 15, 10, 30, 0, 0, time.UTC)
	install = backup.Manifest{CreatedAt: created, Source: backup.BackupSourceInstall, Description: "before <upgrade> & more", FileCount: 3, Pinned: true}
	uninstall = backup.Manifest{CreatedAt: created.Add(90 * time.Minute), Source: backup.BackupSourceSync, FileCount: 1, Compressed: true}
	return
}

func TestContractWindowsBackupsList(t *testing.T) {
	pinUTC(t)
	list := func(t *testing.T, home string, lang i18n.Lang) string {
		t.Helper()
		var out bytes.Buffer
		if err := RunWindowsBackupsList(home, lang, &out); err != nil {
			t.Fatal(err)
		}
		return contractPaths{home: home}.normalize(out.String())
	}
	seed := func(t *testing.T, withInternalDir bool) string {
		home := t.TempDir()
		inst, unin := contractSlotManifests()
		fabricateContractSlot(t, home, "install", inst)
		fabricateContractSlot(t, home, "uninstall", unin)
		if withInternalDir {
			// Directorio interno de reversion de un arnes: no debe aparecer.
			fabricateContractSlot(t, home, "sdd-orchestrator-claude", backup.Manifest{Source: backup.BackupSourceUpgrade, FileCount: 9})
		}
		return home
	}

	var withoutInternal string
	for _, lang := range []i18n.Lang{i18n.LangEN, i18n.LangES} {
		t.Run("two_slots_"+string(lang), func(t *testing.T) {
			got := list(t, seed(t, false), lang)
			assertContractGolden(t, "backups_list_two_slots_"+string(lang), got)
			if lang == i18n.LangEN {
				withoutInternal = got
			}
		})
	}
	t.Run("internal_dir_does_not_show_up", func(t *testing.T) {
		got := list(t, seed(t, true), i18n.LangEN)
		assertContractGolden(t, "backups_list_with_internal_dir_en", got)
		if withoutInternal != "" && got != withoutInternal {
			t.Errorf("la lista con un directorio interno de arnes difiere de la que no lo tiene:\n--- sin\n%s\n--- con\n%s", withoutInternal, got)
		}
	})
	t.Run("only_one_slot_en", func(t *testing.T) {
		home := t.TempDir()
		_, unin := contractSlotManifests()
		fabricateContractSlot(t, home, "uninstall", unin)
		assertContractGolden(t, "backups_list_only_uninstall_en", list(t, home, i18n.LangEN))
	})
	t.Run("unknown_source_falls_back_to_raw_label_es", func(t *testing.T) {
		home := t.TempDir()
		fabricateContractSlot(t, home, "install", backup.Manifest{CreatedAt: time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC)})
		assertContractGolden(t, "backups_list_unknown_source_es", list(t, home, i18n.LangES))
	})
	t.Run("empty_store_en", func(t *testing.T) {
		assertContractGolden(t, "backups_list_empty_en", list(t, t.TempDir(), i18n.LangEN))
	})
}

// ── 1.5 backups restore | delete | rename ────────────────────────────────────

func TestContractWindowsBackupsAction(t *testing.T) {
	pinUTC(t)
	run := func(home, action, id, description string) (string, int) {
		var out bytes.Buffer
		code := RunWindowsBackupsAction(home, action, id, description, &out)
		return contractPaths{home: home}.normalize(out.String()), code
	}

	t.Run("restore_ok", func(t *testing.T) {
		home := t.TempDir()
		snapDir := filepath.Join(home, ".active-stack", "backups", "install")
		snapFile := filepath.Join(snapDir, "snapshot-config.json")
		target := filepath.Join(home, "config.json")
		mustWrite(t, snapFile, "original content")
		mustWrite(t, target, "mutated content")
		m := backup.Manifest{ID: "install", RootDir: snapDir, Source: backup.BackupSourceInstall,
			Entries: []backup.ManifestEntry{{OriginalPath: target, SnapshotPath: snapFile, Existed: true, Mode: 0o644}}}
		if err := backup.WriteManifest(filepath.Join(snapDir, backup.ManifestFilename), m); err != nil {
			t.Fatal(err)
		}
		got, code := run(home, "restore", "install", "")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; out=%s", code, got)
		}
		if b := mustRead(t, target); b != "original content" {
			t.Errorf("target after restore = %q, want %q", b, "original content")
		}
		assertContractGolden(t, "backups_action_restore_ok", got)
	})

	t.Run("delete_ok", func(t *testing.T) {
		home := t.TempDir()
		inst, _ := contractSlotManifests()
		m := fabricateContractSlot(t, home, "install", inst)
		got, code := run(home, "delete", "install", "")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; out=%s", code, got)
		}
		if _, err := os.Stat(m.RootDir); !os.IsNotExist(err) {
			t.Errorf("backup dir still exists after delete (err=%v)", err)
		}
		assertContractGolden(t, "backups_action_delete_ok", got)
	})

	t.Run("rename_ok", func(t *testing.T) {
		home := t.TempDir()
		_, unin := contractSlotManifests()
		m := fabricateContractSlot(t, home, "uninstall", unin)
		got, code := run(home, "rename", "uninstall", "new <label> & co")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; out=%s", code, got)
		}
		updated, err := backup.ReadManifest(filepath.Join(m.RootDir, backup.ManifestFilename))
		if err != nil {
			t.Fatal(err)
		}
		if updated.Description != "new <label> & co" {
			t.Errorf("description after rename = %q", updated.Description)
		}
		assertContractGolden(t, "backups_action_rename_ok", got)
	})

	for _, action := range []string{"restore", "delete", "rename"} {
		t.Run("unknown_id_"+action, func(t *testing.T) {
			home := t.TempDir()
			inst, _ := contractSlotManifests()
			m := fabricateContractSlot(t, home, "install", inst)
			got, code := run(home, action, "does-not-exist", "x")
			if code != 1 {
				t.Fatalf("exit = %d, want 1; out=%s", code, got)
			}
			if _, err := os.Stat(m.RootDir); err != nil {
				t.Errorf("an unknown id must not touch existing backups: %v", err)
			}
			assertContractGolden(t, "backups_action_unknown_id_"+action, got)
		})
	}

	t.Run("unknown_action_existing_id", func(t *testing.T) {
		home := t.TempDir()
		inst, _ := contractSlotManifests()
		m := fabricateContractSlot(t, home, "install", inst)
		got, code := run(home, "frobnicate", "install", "")
		if code != 1 {
			t.Fatalf("exit = %d, want 1; out=%s", code, got)
		}
		if _, err := os.Stat(m.RootDir); err != nil {
			t.Errorf("an unknown action must not touch the backup: %v", err)
		}
		assertContractGolden(t, "backups_action_unknown_action_existing_id", got)
	})

	t.Run("unknown_action_unknown_id_not_found_wins", func(t *testing.T) {
		got, code := run(t.TempDir(), "frobnicate", "does-not-exist", "")
		if code != 1 {
			t.Fatalf("exit = %d, want 1; out=%s", code, got)
		}
		assertContractGolden(t, "backups_action_unknown_action_unknown_id", got)
	})

	t.Run("unreadable_manifest", func(t *testing.T) {
		home := t.TempDir()
		mustWrite(t, filepath.Join(home, ".active-stack", "backups", "install", backup.ManifestFilename), "{")
		got, code := run(home, "delete", "install", "")
		if code != 1 {
			t.Fatalf("exit = %d, want 1; out=%s", code, got)
		}
		assertContractGolden(t, "backups_action_unreadable_manifest", got)
	})

	for _, action := range []string{"delete", "rename"} {
		t.Run("raw_action_error_"+action, func(t *testing.T) {
			// root_dir vacio: la accion devuelve su error crudo, sin ruta.
			home := t.TempDir()
			mustWrite(t, filepath.Join(home, ".active-stack", "backups", "install", backup.ManifestFilename),
				`{"id":"install","created_at":"2026-03-15T10:30:00Z","root_dir":"","entries":null}`)
			got, code := run(home, action, "install", "x")
			if code != 1 {
				t.Fatalf("exit = %d, want 1; out=%s", code, got)
			}
			assertContractGolden(t, "backups_action_raw_error_"+action, got)
		})
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// ── 1.6 detect en tres piezas ────────────────────────────────────────────────

// contractDetectMaskRE reconoce el sobre de detect y deja capturados los
// valores que dependen de la maquina. Como la expresion exige el orden de las
// claves y el salto de linea final, un cambio de sobre hace fallar la prueba.
var contractDetectMaskRE = regexp.MustCompile(
	`^(\{"detected_agents":.*?,"dependencies":\{"dependencies":)(\[.*\])(,"all_present":)(true|false)(,"missing_required":)(null|\[[^\]]*\])(,"missing_optional":)(null|\[[^\]]*\])(\}\}\n)$`)

func maskContractDetect(t *testing.T, raw string) string {
	t.Helper()
	m := contractDetectMaskRE.FindStringSubmatch(raw)
	if m == nil {
		t.Fatalf("detect output does not match the expected envelope (key order, types, trailing newline):\n%q", raw)
	}
	return m[1] + `"<machine: array of dependency entries>"` + m[3] + `"<machine: bool>"` + m[5] +
		`"<machine: array|null>"` + m[7] + `"<machine: array|null>"` + m[9]
}

func TestContractWindowsDetectShapeAndAgents(t *testing.T) {
	detect := func(t *testing.T, home string, reg install.Registry) string {
		t.Helper()
		var out bytes.Buffer
		if err := RunWindowsDetect(home, reg, &out); err != nil {
			t.Fatal(err)
		}
		return contractPaths{home: home}.normalize(maskContractDetect(t, out.String()))
	}
	t.Run("empty_home_filtered_registry", func(t *testing.T) {
		assertContractGolden(t, "detect_shape_empty_home", detect(t, t.TempDir(), contractRegistryFor(model.AgentClaude)))
	})
	t.Run("agents_filtered_by_registry", func(t *testing.T) {
		home := t.TempDir()
		// claude y opencode (con adaptador), cursor y codex (detectados SIN adaptador),
		// windsurf como ARCHIVO (no es carpeta: no se detecta) y una carpeta huerfana.
		mkContractDirs(t, home, ".claude", ".config/opencode", ".cursor", ".codex", ".codeium/windsurf!", ".unknown-agent")
		assertContractGolden(t, "detect_agents_filtered", detect(t, home, contractRegistryFor(model.AgentClaude, model.AgentOpenCode)))
	})
	t.Run("agents_unfiltered_with_nil_registry", func(t *testing.T) {
		home := t.TempDir()
		mkContractDirs(t, home, ".claude", ".cursor", ".codex", ".codeium/windsurf!", ".unknown-agent")
		assertContractGolden(t, "detect_agents_nil_registry", detect(t, home, nil))
	})
	t.Run("all_agents_without_adapter_is_empty_list_not_null", func(t *testing.T) {
		home := t.TempDir()
		mkContractDirs(t, home, ".codex")
		assertContractGolden(t, "detect_agents_none_supported", detect(t, home, contractRegistryFor()))
	})
}

func TestContractWindowsDetectDependenciesBlock(t *testing.T) {
	encode := func(t *testing.T, report system.DependencyReport, profile system.PlatformProfile) string {
		t.Helper()
		var out bytes.Buffer
		err := json.NewEncoder(&out).Encode(windowsDetectResponse{
			DetectedAgents: []string{"claude"},
			Dependencies:   toWindowsDependenciesResponse(report, profile),
		})
		if err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	deps := []system.Dependency{
		{Name: "git", Required: true, Installed: true, Version: "2.43.0", InstallHint: "install git"},
		{Name: "node", Required: true, Installed: false, InstallHint: "install <node> & npm"},
		{Name: "curl", Required: true, Installed: false, InstallHint: "curl is pre-installed on Windows 10+"},
		{Name: "brew", Required: false, Installed: false},
	}
	t.Run("nil_lists_are_null_windows", func(t *testing.T) {
		got := encode(t, system.DependencyReport{Dependencies: deps, AllPresent: false}, system.PlatformProfile{OS: "windows"})
		assertContractGolden(t, "detect_dependencies_nil_lists_windows", got)
	})
	t.Run("empty_lists_are_brackets_windows", func(t *testing.T) {
		got := encode(t, system.DependencyReport{Dependencies: deps, AllPresent: true, MissingRequired: []string{}, MissingOptional: []string{}}, system.PlatformProfile{OS: "windows"})
		assertContractGolden(t, "detect_dependencies_empty_lists_windows", got)
	})
	t.Run("filled_lists_linux_apt", func(t *testing.T) {
		got := encode(t, system.DependencyReport{Dependencies: deps, MissingRequired: []string{"node", "curl"}, MissingOptional: []string{"brew"}},
			system.PlatformProfile{OS: "linux", PackageManager: "apt"})
		assertContractGolden(t, "detect_dependencies_filled_linux_apt", got)
	})
	t.Run("no_dependencies_at_all", func(t *testing.T) {
		got := encode(t, system.DependencyReport{}, system.PlatformProfile{OS: "darwin"})
		assertContractGolden(t, "detect_dependencies_zero_darwin", got)
	})
	t.Run("envelope_order_is_part_of_the_golden", func(t *testing.T) {
		var out bytes.Buffer
		if err := json.NewEncoder(&out).Encode(windowsDetectResponse{}); err != nil {
			t.Fatal(err)
		}
		assertContractGolden(t, "detect_envelope_zero_value", out.String())
	})
}

var (
	_ = context.Background
	_ = errors.New
	_ = uninstall.StrategyTargeted
)
