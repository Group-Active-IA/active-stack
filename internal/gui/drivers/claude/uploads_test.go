package claude

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestArgumentsAddOnlyTheUploadFolderWhenReadIsOffered(t *testing.T) {
	dir := t.TempDir()
	opts := launchOptions{filesDir: dir}
	args := buildArguments(true, "", nil, true, opts)
	at := slices.Index(args, "--add-dir")
	if at < 0 || args[at+1] != dir || (at+2 < len(args) && !strings.HasPrefix(args[at+2], "--")) {
		t.Fatalf("args = %v", args)
	}
	if slices.Contains(buildArguments(true, "", nil, false, opts), "--add-dir") {
		t.Fatal("no Read, yet the folder was added")
	}
	if slices.Contains(buildArguments(false, "", nil, true, opts), "--add-dir") {
		t.Fatal("the conversation-only profile got the folder")
	}
	if slices.Contains(buildArguments(true, "", nil, true, launchOptions{}), "--add-dir") {
		t.Fatal("a chat without uploads got a folder")
	}
}

func TestOnlyAnEditDriverDeclaresLocalFiles(t *testing.T) {
	if New("claude").Capabilities().LocalFiles || !NewPermissionVerification("claude").Capabilities().LocalFiles {
		t.Fatal("local files must follow the Read tool")
	}
}

func TestPathPrefixGoesFirstAndOnlyInTheCopy(t *testing.T) {
	env := []string{"A=1", "Path=/win:/x", "B=2"}
	got := withPathPrefix(env, "P")
	want := "Path=P" + string(filepath.ListSeparator) + "/win:/x"
	if got[1] != want || env[1] != "Path=/win:/x" || len(got) != 3 {
		t.Fatalf("got %v", got)
	}
	if got := withPathPrefix([]string{"A=1"}, "P"); got[len(got)-1] != "PATH=P" {
		t.Fatalf("got %v", got)
	}
}

func TestDenyRulesThatReachTheUploadFolderTurnUploadsOff(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".active-stack", "adjuntos", "chat1")
	allowed := []string{"Read(**/.env)", "Read(**/*.pem)", "Read(**/credentials*)", "Read(//c/otro/**)", "Read(/src/**)"}
	if denyBlocksFolder(allowed, dir) {
		t.Fatal("unrelated rules blocked the folder")
	}
	for _, rule := range []string{"Read", "Read(**/.active-stack/**)", "Read(**/adjuntos)", "Read(**/*.pdf)", "Read(//" + posixAbsolute(dir) + "/**)", "Read(**)", "Read(oops"} {
		if !denyBlocksFolder([]string{rule}, dir) {
			t.Errorf("%q did not block the folder", rule)
		}
	}
}

func TestSendRefusesUploadsOutsideTheFolderOrWithoutOne(t *testing.T) {
	dir := t.TempDir()
	s := &conversation{filesDir: dir}
	good := drivers.LocalFile{Name: "a.pdf", Path: filepath.Join(dir, "a.pdf"), TextPath: filepath.Join(dir, "a.txt")}
	if err := s.checkLocalFiles(drivers.Message{Files: []drivers.LocalFile{good}}); err != nil {
		t.Fatal(err)
	}
	for name, f := range map[string]drivers.LocalFile{
		"outside":      {Name: "a.pdf", Path: filepath.Join(filepath.Dir(dir), "a.pdf")},
		"traversal":    {Name: "a.pdf", Path: filepath.Join(dir, "..", "a.pdf")},
		"text outside": {Name: "a.pdf", Path: good.Path, TextPath: filepath.Join(filepath.Dir(dir), "a.txt")},
		"folder":       {Name: "a.pdf", Path: dir},
		"no path":      {Name: "a.pdf"},
	} {
		if err := s.checkLocalFiles(drivers.Message{Files: []drivers.LocalFile{f}}); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if err := (&conversation{}).checkLocalFiles(drivers.Message{Files: []drivers.LocalFile{good}}); err == nil {
		t.Fatal("a chat without Read took an upload")
	}
	if (&conversation{}).AcceptsLocalFiles() || !s.AcceptsLocalFiles() {
		t.Fatal("AcceptsLocalFiles must follow the folder")
	}
	pdf := drivers.Attachment{Name: "a.pdf", MediaType: drivers.MediaPDF, Data: []byte("%PDF-")}
	if err := s.checkLocalFiles(drivers.Message{Attachments: []drivers.Attachment{pdf}}); err == nil {
		t.Fatal("an inline PDF was accepted")
	}
}
