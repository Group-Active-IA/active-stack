package diag

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecordWritesMetadataOnly(t *testing.T) {
	log := &Log{Path: filepath.Join(t.TempDir(), "sub", "d.log")}
	log.Record(Entry{Agent: "claude", Kind: "protocol.warning", Code: "line_too_large"})
	data, err := os.ReadFile(log.Path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, `"agent":"claude"`) || !strings.Contains(text, `"code":"line_too_large"`) || strings.Count(text, "\n") != 1 {
		t.Fatalf("log = %q", text)
	}
}

func TestRecordRotatesAndKeepsOneOldFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "d.log")
	if err := os.WriteFile(path, make([]byte, maxBytes), 0o600); err != nil {
		t.Fatal(err)
	}
	(&Log{Path: path}).Record(Entry{Agent: "codex", Kind: "k"})
	if _, err := os.Stat(path + ".1"); err != nil {
		t.Fatal("the full log must move to .1")
	}
	if info, _ := os.Stat(path); info.Size() > 1<<10 {
		t.Fatalf("new log size = %d", info.Size())
	}
}

func TestNilAndEmptyLogsAreSafe(t *testing.T) {
	var nilLog *Log
	nilLog.Record(Entry{})
	(&Log{}).Record(Entry{})
}
