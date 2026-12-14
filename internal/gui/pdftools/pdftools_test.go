package pdftools

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type entry struct {
	name string
	body string
	mode os.FileMode
}

func buildZip(t *testing.T, entries ...entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		if e.mode != 0 {
			h.SetMode(e.mode)
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func goodZip(t *testing.T) []byte {
	return buildZip(t,
		entry{"poppler-1/Library/bin/pdftoppm.exe", "exe1", 0},
		entry{"poppler-1/Library/bin/pdfinfo.exe", "exe2", 0},
		entry{"poppler-1/share/readme.txt", "hola", 0})
}

// serve returns a Tools that downloads data from a local server; hits counts requests.
func serve(t *testing.T, data []byte, mutate func(*Source)) (*Tools, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		time.Sleep(30 * time.Millisecond)
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	sum := sha256.Sum256(data)
	source := Source{URL: srv.URL, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(data)), Version: "1",
		BinDir: filepath.Join("Library", "bin"), Executables: []string{"pdftoppm.exe", "pdfinfo.exe"}, MaxUnpacked: 1 << 20}
	if mutate != nil {
		mutate(&source)
	}
	tools := newTools(t.TempDir(), &source, srv.Client())
	t.Cleanup(tools.Close)
	return tools, &hits
}

func TestInstallsVerifiedPackageAndReportsBinDir(t *testing.T) {
	tools, _ := serve(t, goodZip(t), nil)
	if s := tools.Status(); s.State != Missing || tools.BinDir() != "" {
		t.Fatalf("before = %+v", s)
	}
	if s := tools.Ensure(context.Background()); s.State != Ready {
		t.Fatalf("after = %+v", s)
	}
	bin := tools.BinDir()
	for _, name := range []string{"pdftoppm.exe", "pdfinfo.exe"} {
		if _, err := os.Stat(filepath.Join(bin, name)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(tools.installDir(), "share", "readme.txt")); err != nil {
		t.Fatal("the top folder was not dropped:", err)
	}
	// No download or staging leftovers.
	left, _ := filepath.Glob(filepath.Join(tools.root, ".*"))
	if len(left) != 0 {
		t.Fatalf("leftovers = %v", left)
	}
	// A new instance finds the install without downloading.
	again := newTools(filepath.Dir(filepath.Dir(tools.root)), tools.source, nil)
	if again.Status().State != Ready {
		t.Fatal("an existing install was not recognised")
	}
}

func TestChecksumMismatchInstallsNothing(t *testing.T) {
	tools, _ := serve(t, goodZip(t), func(s *Source) { s.SHA256 = "00" + s.SHA256[2:] })
	s := tools.Ensure(context.Background())
	if s.State != Failed || s.Reason != ReasonChecksum {
		t.Fatalf("status = %+v", s)
	}
	if _, err := os.Stat(tools.installDir()); err == nil {
		t.Fatal("a package with a wrong sha256 was unpacked")
	}
}

func TestSizeIsBoundedByThePinnedSize(t *testing.T) {
	data := goodZip(t)
	tools, _ := serve(t, data, func(s *Source) { s.Size = int64(len(data)) - 1 })
	if s := tools.Ensure(context.Background()); s.State != Failed {
		t.Fatalf("status = %+v", s)
	}
}

func TestRefusesUnsafeArchives(t *testing.T) {
	for name, entries := range map[string][]entry{
		"zip-slip":    {{"../evil.txt", "x", 0}},
		"nested slip": {{"poppler-1/../../evil.txt", "x", 0}},
		"absolute":    {{"/evil.txt", "x", 0}},
		"drive":       {{"C:/evil.txt", "x", 0}},
		"symlink":     {{"poppler-1/Library/bin/pdftoppm.exe", "..\\..\\x", os.ModeSymlink | 0o777}},
		"no tools":    {{"poppler-1/readme.txt", "x", 0}},
	} {
		tools, _ := serve(t, buildZip(t, entries...), nil)
		if s := tools.Ensure(context.Background()); s.State != Failed || s.Reason != ReasonExtract {
			t.Errorf("%s: status = %+v", name, s)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(tools.root), "evil.txt")); err == nil {
			t.Errorf("%s: wrote outside the folder", name)
		}
		if _, err := os.Stat(tools.installDir()); err == nil {
			t.Errorf("%s: installed", name)
		}
	}
}

func TestUnpackedSizeIsBounded(t *testing.T) {
	big := string(bytes.Repeat([]byte("a"), 4096))
	tools, _ := serve(t, buildZip(t, entry{"p/Library/bin/pdftoppm.exe", big, 0}, entry{"p/Library/bin/pdfinfo.exe", big, 0}),
		func(s *Source) { s.MaxUnpacked = 4096 })
	if s := tools.Ensure(context.Background()); s.State != Failed || s.Reason != ReasonExtract {
		t.Fatalf("status = %+v", s)
	}
}

func TestConcurrentCallsShareOneDownload(t *testing.T) {
	tools, hits := serve(t, goodZip(t), nil)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if s := tools.Ensure(context.Background()); s.State != Ready {
				t.Errorf("status = %+v", s)
			}
		}()
	}
	wg.Wait()
	if hits.Load() != 1 {
		t.Fatalf("downloads = %d", hits.Load())
	}
	tools.Ensure(context.Background())
	if hits.Load() != 1 {
		t.Fatal("a ready install downloaded again")
	}
}

func TestStartAnswersDownloadingAndRetryAfterFailure(t *testing.T) {
	good := goodZip(t)
	var fail atomic.Bool
	fail.Store(true)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			http.Error(w, "no", http.StatusServiceUnavailable)
			return
		}
		time.Sleep(50 * time.Millisecond)
		_, _ = w.Write(good)
	}))
	defer srv.Close()
	sum := sha256.Sum256(good)
	source := Source{URL: srv.URL, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(good)), Version: "1",
		BinDir: filepath.Join("Library", "bin"), Executables: []string{"pdftoppm.exe", "pdfinfo.exe"}, MaxUnpacked: 1 << 20}
	tools := newTools(t.TempDir(), &source, srv.Client())
	defer tools.Close()

	if s := tools.Ensure(context.Background()); s.State != Failed || s.Reason != ReasonDownload {
		t.Fatalf("offline = %+v", s)
	}
	fail.Store(false)
	if s := tools.Start(); s.State != Downloading {
		t.Fatalf("start = %+v", s)
	}
	deadline := time.Now().Add(5 * time.Second)
	for tools.Status().State == Downloading && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if s := tools.Status(); s.State != Ready {
		t.Fatalf("after retry = %+v", s)
	}
}

func TestDeletedInstallShowsAsMissing(t *testing.T) {
	tools, _ := serve(t, goodZip(t), nil)
	tools.Ensure(context.Background())
	if err := os.RemoveAll(tools.installDir()); err != nil {
		t.Fatal(err)
	}
	if s := tools.Status(); s.State != Missing || tools.BinDir() != "" {
		t.Fatalf("status = %+v", s)
	}
}

func TestUnsupportedSystemNeverDownloads(t *testing.T) {
	tools := newTools(t.TempDir(), nil, nil)
	if s := tools.Start(); s.State != Unsupported {
		t.Fatalf("start = %+v", s)
	}
	if s := tools.Ensure(context.Background()); s.State != Unsupported || tools.BinDir() != "" {
		t.Fatalf("ensure = %+v", s)
	}
	var none *Tools
	if none.Status().State != Unsupported || none.BinDir() != "" {
		t.Fatal("a nil Tools must be unsupported")
	}
}

func TestPinnedSourceIsComplete(t *testing.T) {
	for system, s := range sources {
		if s.Lock != "" {
			parsed, err := parseLock(s.Lock)
			if err != nil || s.Size != parsed.total() || s.Version == "" || len(s.Executables) == 0 || s.BinDir != "bin" {
				t.Errorf("%s: incomplete conda source (%v)", system, err)
			}
			continue
		}
		if len(s.SHA256) != 64 || s.Size <= 0 || s.Version == "" || len(s.Executables) == 0 || s.MaxUnpacked <= s.Size || s.URL[:8] != "https://" {
			t.Errorf("%s: incomplete source %+v", system, s)
		}
	}
	for _, system := range []string{"windows/amd64", "linux/amd64", "linux/arm64", "darwin/amd64", "darwin/arm64"} {
		if _, ok := sources[system]; !ok {
			t.Errorf("%s has no source", system)
		}
	}
}

func TestPlannedBinDirIsFixedBeforeAndAfterTheInstall(t *testing.T) {
	tools, _ := serve(t, goodZip(t), nil)
	planned := tools.PlannedBinDir()
	if planned == "" || tools.BinDir() != "" {
		t.Fatalf("planned %q, bin %q", planned, tools.BinDir())
	}
	tools.Ensure(context.Background())
	if tools.BinDir() != planned {
		t.Fatalf("bin %q differs from planned %q", tools.BinDir(), planned)
	}
	if newTools(t.TempDir(), nil, nil).PlannedBinDir() != "" {
		t.Fatal("an unsupported system must plan nothing")
	}
}
