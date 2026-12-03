package session

import (
	"encoding/base64"
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestClaudeQuotaWindowsCommandUsesAbsoluteLauncherAndLiteralPath(t *testing.T) {
	capability := strings.Repeat("a", 32)
	exe := `C:\Program Files\L'étoile & Co\active-stack.exe`
	command, err := quotaStatusLineCommand(exe, capability, capability)
	if err != nil {
		t.Fatal(err)
	}
	launcher, encoded, ok := strings.Cut(command, " -NoLogo -NoProfile -NonInteractive -EncodedCommand ")
	if !ok || !strings.HasSuffix(launcher, "/WindowsPowerShell/v1.0/powershell.exe") {
		t.Fatalf("unexpected launcher: %s", launcher)
	}
	payload, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(payload)%2 != 0 {
		t.Fatalf("invalid Windows shell encoding: %v", err)
	}
	words := make([]uint16, len(payload)/2)
	for i := range words {
		words[i] = binary.LittleEndian.Uint16(payload[2*i:])
	}
	want := `& 'C:\Program Files\L''étoile & Co\active-stack.exe' gui-claude-quota ` + capability + " " + capability
	if got := string(utf16.Decode(words)); got != want {
		t.Fatalf("invocation = %q; want %q", got, want)
	}
}
