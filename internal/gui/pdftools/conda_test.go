package pdftools

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestEveryLockPinsPopplerAndMicromamba(t *testing.T) {
	for _, platform := range []string{"linux-64", "linux-aarch64", "osx-64", "osx-arm64"} {
		raw, err := locks.ReadFile("locks/" + platform + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := parseLock(string(raw))
		if err != nil {
			t.Fatalf("%s: %v", platform, err)
		}
		poppler := false
		for _, p := range parsed.packages {
			if !strings.Contains(p.url, "/"+platform+"/") && !strings.Contains(p.url, "/noarch/") {
				t.Errorf("%s: package of another platform %s", platform, p.url)
			}
			poppler = poppler || strings.HasPrefix(p.name(), "poppler-"+condaPoppler+"-")
		}
		if !poppler || !strings.Contains(parsed.micromamba.url, "/"+platform+"/micromamba-") {
			t.Errorf("%s: poppler %v, micromamba %s", platform, poppler, parsed.micromamba.url)
		}
	}
}

func TestLockRefusesWhatIsNotPinned(t *testing.T) {
	sum := strings.Repeat("a", 64)
	good := "micromamba " + condaChannel + "linux-64/micromamba-2.10.0-0.tar.bz2 " + sum + " 10\n"
	for name, text := range map[string]string{
		"other host":     good + "package https://example.com/x-1.conda " + sum + " 10",
		"no sha256":      good + "package " + condaChannel + "linux-64/x-1.conda abc 10",
		"no size":        good + "package " + condaChannel + "linux-64/x-1.conda " + sum + " 0",
		"query":          good + "package " + condaChannel + "linux-64/x-1.conda?y " + sum + " 10",
		"other type":     good + "package " + condaChannel + "linux-64/x-1.sh " + sum + " 10",
		"repeated":       good + "package " + condaChannel + "linux-64/x-1.conda " + sum + " 10\npackage " + condaChannel + "linux-64/x-1.conda " + sum + " 10",
		"no micromamba":  "package " + condaChannel + "linux-64/x-1.conda " + sum + " 10",
		"no packages":    good,
		"unknown kind":   good + "script " + condaChannel + "linux-64/x-1.conda " + sum + " 10",
		"upper case sum": good + "package " + condaChannel + "linux-64/x-1.conda " + strings.Repeat("A", 64) + " 10",
	} {
		if _, err := parseLock(text); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// condaServer serves the fake micromamba and the given packages; the lock it
// returns points at it (the test client accepts its host in place of conda-forge).
func condaServer(t *testing.T, packages map[string][]byte, corrupt string) (*Tools, string) {
	t.Helper()
	micromamba, err := os.ReadFile(filepath.Join("testdata", "fake-micromamba.tar.bz2"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{"linux-64/micromamba-2.10.0-0.tar.bz2": micromamba}
	for name, data := range packages {
		files["linux-64/"+name] = data
	}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, ok := files[strings.TrimPrefix(r.URL.Path, "/conda-forge/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	line := func(kind, name string, data []byte) string {
		sum := sha256.Sum256(data)
		if name == corrupt {
			sum[0] ^= 0xff
		}
		return fmt.Sprintf("%s %slinux-64/%s %s %d\n", kind, condaChannel, name, hex.EncodeToString(sum[:]), len(data))
	}
	lockText := line("micromamba", "micromamba-2.10.0-0.tar.bz2", micromamba)
	for name, data := range packages {
		lockText += line("package", name, data)
	}
	parsed, err := parseLock(lockText)
	if err != nil {
		t.Fatal(err)
	}
	client := srv.Client()
	base := client.Transport.(*http.Transport)
	transport := base.Clone()
	// conda.anaconda.org is answered by the test server.
	transport.DialTLSContext = nil
	client.Transport = rewriteHost{base: transport, host: srv.Listener.Addr().String()}
	source := Source{Lock: lockText, Size: parsed.total(), Version: "test", BinDir: "bin", Executables: []string{"pdftoppm", "pdfinfo"}}
	return newTools(t.TempDir(), &source, client), srv.URL
}

type rewriteHost struct {
	base http.RoundTripper
	host string
}

func (r rewriteHost) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Host, clone.Host = r.host, ""
	return r.base.RoundTrip(clone)
}

func TestCondaInstallChecksEveryPackageBeforeInstalling(t *testing.T) {
	tools, _ := condaServer(t, map[string][]byte{"poppler-1.conda": []byte("poppler"), "libz-1.conda": []byte("zlib")}, "libz-1.conda")
	status := tools.Ensure(context.Background())
	if status.State != Failed || status.Reason != ReasonChecksum {
		t.Fatalf("status = %+v", status)
	}
	if _, err := os.Stat(tools.installDir()); !os.IsNotExist(err) {
		t.Fatal("a failed check must install nothing")
	}
}

func TestCondaInstallRunsMicromambaOffline(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake micromamba is a shell script")
	}
	tools, _ := condaServer(t, map[string][]byte{"poppler-1.conda": []byte("poppler"), "libz-1.conda": []byte("zlib")}, "")
	if status := tools.Ensure(context.Background()); status.State != Ready {
		t.Fatalf("status = %+v", status)
	}
	if tools.BinDir() != filepath.Join(tools.installDir(), "bin") {
		t.Fatalf("bin = %q", tools.BinDir())
	}
	// Without the marker a folder is a half install.
	if err := os.Remove(filepath.Join(tools.installDir(), completeMarker)); err != nil {
		t.Fatal(err)
	}
	if tools.Status().State == Ready {
		t.Fatal("an install without the marker must not count")
	}
	if leftovers, _ := filepath.Glob(filepath.Join(tools.root, ".stage-*")); len(leftovers) != 0 {
		t.Fatalf("staging left behind: %v", leftovers)
	}
}

func TestCondaInstallFailureLeavesNothing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake micromamba is a shell script")
	}
	tools, _ := condaServer(t, map[string][]byte{"fail-1.conda": []byte("x")}, "")
	if status := tools.Ensure(context.Background()); status.State != Failed || status.Reason != ReasonInstall {
		t.Fatalf("status = %+v", status)
	}
	if _, err := os.Stat(tools.installDir()); !os.IsNotExist(err) {
		t.Fatal("a failed install must be removed")
	}
}

func TestExtractMicromambaWritesOnlyTheProgram(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "micromamba")
	if err := extractMicromamba(filepath.Join("testdata", "fake-micromamba.tar.bz2"), target); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("entries = %v", entries)
	}
	if err := extractMicromamba(filepath.Join("testdata", "fake-micromamba.tar.bz2"), target); err == nil {
		t.Fatal("must not overwrite an existing file")
	}
}

func TestLockAcceptsAWellFormedList(t *testing.T) {
	sum := strings.Repeat("a", 64)
	text := "# comment\nmicromamba " + condaChannel + "linux-64/micromamba-2.10.0-0.tar.bz2 " + sum + " 10\n" +
		"package " + condaChannel + "linux-64/x-1.conda " + sum + " 20\n"
	parsed, err := parseLock(text)
	if err != nil || len(parsed.packages) != 1 || parsed.total() != 30 {
		t.Fatalf("parsed %+v, %v", parsed, err)
	}
}
