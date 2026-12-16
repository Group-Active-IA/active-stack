package uninstall_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Desinstalar quita solo la entrada y el archivo de guía propios.
func TestUninstall_PrimaryAgent_RemovesDeliveryGuidance(t *testing.T) {
	cases := []struct {
		name string
		seed []string
		want []string
	}{
		{"keeps the person's entries", []string{"mine.md", "OWN"}, []string{"mine.md"}},
		{"drops the empty key", []string{"OWN"}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			homeDir := t.TempDir()
			settingsPath := homeDir + "/settings.json"
			guidance := filepath.Join(filepath.Dir(settingsPath), "active-stack", "delivery.md")
			seed := append([]string{}, tc.seed...)
			for i, v := range seed {
				if v == "OWN" {
					seed[i] = filepath.ToSlash(guidance)
				}
			}
			raw, _ := json.Marshal(map[string]any{"theme": "x", "instructions": seed})
			if err := os.WriteFile(settingsPath, raw, 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(guidance), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(guidance, []byte("g"), 0o644); err != nil {
				t.Fatal(err)
			}

			runPrimaryAgentUninstall(t, homeDir)

			var root struct {
				Theme        string   `json:"theme"`
				Instructions []string `json:"instructions"`
			}
			after, err := os.ReadFile(settingsPath)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(after, &root); err != nil {
				t.Fatalf("settings invalid: %v\n%s", err, after)
			}
			if !reflect.DeepEqual(root.Instructions, tc.want) || root.Theme != "x" {
				t.Errorf("settings after uninstall = %s", after)
			}
			if _, err := os.Stat(guidance); !os.IsNotExist(err) {
				t.Errorf("guidance file must be removed (stat err = %v)", err)
			}
		})
	}
}
