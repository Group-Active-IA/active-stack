package session

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSessionHistoryConsentEraseAndProfileIsolation(t *testing.T) {
	primary := NewContentStore(t.TempDir())
	other := NewContentStore(t.TempDir())
	project, id := strings.Repeat("a", 32), strings.Repeat("b", 32)
	info := Session{ID: id, ProjectID: project, Mode: "ODD", Agent: "codex", Running: true}
	if primary.Enabled(project) || other.Enabled(project) {
		t.Fatal("capture must default to off")
	}
	if err := primary.Record(info); err != nil {
		t.Fatal(err)
	}
	if err := primary.Append(project, id, []byte("private default output")); err != nil {
		t.Fatal(err)
	}
	if data, err := primary.Read(project, id); err != nil || len(data) != 0 {
		t.Fatalf("default output: %q, %v", data, err)
	}

	if err := primary.SetEnabled(project, true); err != nil {
		t.Fatal(err)
	}
	block := bytes.Repeat([]byte("x"), maxSavedOutput+1)
	if err := primary.Append(project, id, block); err != nil {
		t.Fatal(err)
	}
	if data, err := primary.Read(project, id); err != nil || !bytes.Equal(data, block[:maxSavedOutput]) {
		t.Fatalf("copied bytes: %d, %v", len(data), err)
	}
	if other.Enabled(project) || len(other.List(project)) != 0 {
		t.Fatal("history crossed into another profile")
	}
	if err := primary.Erase(project); err != nil {
		t.Fatal(err)
	}
	if err := primary.Append(project, id, []byte("after delete")); err != nil {
		t.Fatal(err)
	}
	if data, err := primary.Read(project, id); err != nil || len(data) != 0 || primary.Enabled(project) {
		t.Fatalf("delete incorrectly retained capture: %q, %v", data, err)
	}
	info.Archived, info.Running = true, false
	if got := primary.List(project); !reflect.DeepEqual(got, []Session{info}) {
		t.Fatalf("history metadata: %+v", got)
	}
}

func TestSessionHistoryDoesNotFollowRedirectedStore(t *testing.T) {
	store := NewContentStore(t.TempDir())
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(store.home, ".active-stack")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := store.SetEnabled(strings.Repeat("c", 32), true); err == nil {
		t.Fatal("redirected history store accepted")
	}
	entries, err := os.ReadDir(outside)
	if err != nil || len(entries) != 0 {
		t.Fatalf("redirected directory changed: %d, %v", len(entries), err)
	}
}

type registeredHistory struct{ dir, id string }

func (r registeredHistory) OpenProject(id string) (*os.Root, error) {
	if id != r.id {
		return nil, ErrNotFound
	}
	return os.OpenRoot(r.dir)
}

func TestSessionHistoryArchiveRespectsCursorAndProject(t *testing.T) {
	store := NewContentStore(t.TempDir())
	project, id := strings.Repeat("d", 32), strings.Repeat("e", 32)
	m := NewManager(registeredHistory{t.TempDir(), project}, nil, store)
	info := Session{ID: id, ProjectID: project, Running: true}
	if err := store.Record(info); err != nil {
		t.Fatal(err)
	}
	if err := m.writeContentPolicy(project, true, false); err != nil {
		t.Fatal(err)
	}
	if err := store.Append(project, id, []byte("fixture")); err != nil {
		t.Fatal(err)
	}
	out, err := m.outputForProject(project, id, 3)
	if err != nil || string(out.Data) != "ture" || out.Offset != 7 || out.Running {
		t.Fatalf("archived cursor: %+v, %v", out, err)
	}
	if _, err := m.outputForProject(strings.Repeat("f", 32), id, 0); err == nil {
		t.Fatal("retrieved output from wrong project")
	}
}
