package pdftools

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestLiveInstallRendersAPage downloads the real pinned Poppler of this system
// into a temporary home and renders a page with it. Set ACTIVE_STACK_LIVE_POPPLER=1.
func TestLiveInstallRendersAPage(t *testing.T) {
	if os.Getenv("ACTIVE_STACK_LIVE_POPPLER") != "1" {
		t.Skip("set ACTIVE_STACK_LIVE_POPPLER=1 to download the real Poppler")
	}
	home := t.TempDir()
	tools := New(home)
	if tools.Status().State == Unsupported {
		t.Fatal("this system has no pinned Poppler")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	start := time.Now()
	if status := tools.Ensure(ctx); status.State != Ready {
		t.Fatalf("status = %+v", status)
	}
	t.Logf("installed in %s at %s", time.Since(start).Round(time.Second), tools.BinDir())
	pdf := filepath.Join(home, "nota.pdf")
	if err := os.WriteFile(pdf, []byte(livePDF), 0o600); err != nil {
		t.Fatal(err)
	}
	// Only the folder the panel gives Claude: no system Poppler on PATH.
	render := exec.CommandContext(ctx, filepath.Join(tools.BinDir(), "pdftoppm"), "-f", "1", "-l", "1", "-png", "-r", "60", pdf, filepath.Join(home, "page"))
	render.Env = []string{"PATH=" + tools.BinDir() + ":/usr/bin:/bin", "HOME=" + home}
	if out, err := render.CombinedOutput(); err != nil {
		t.Fatalf("pdftoppm: %v: %s", err, out)
	}
	pages, _ := filepath.Glob(filepath.Join(home, "page*.png"))
	if len(pages) != 1 {
		t.Fatalf("pages = %v", pages)
	}
	png, err := os.ReadFile(pages[0])
	if err != nil || !bytes.HasPrefix(png, []byte("\x89PNG")) || len(png) < 200 {
		t.Fatalf("page is not a PNG (%d bytes, %v)", len(png), err)
	}
	info, err := exec.CommandContext(ctx, filepath.Join(tools.BinDir(), "pdfinfo"), pdf).CombinedOutput()
	if err != nil || !bytes.Contains(info, []byte("Pages:")) {
		t.Fatalf("pdfinfo: %v: %s", err, info)
	}
	t.Logf("rendered %s (%d bytes)", filepath.Base(pages[0]), len(png))
	if out := os.Getenv("ACTIVE_STACK_LIVE_POPPLER_OUT"); out != "" {
		_ = os.WriteFile(filepath.Join(out, "page-"+filepath.Base(filepath.Dir(tools.BinDir()))+".png"), png, 0o644)
	}
}

const livePDF = "%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n" +
	"3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 300 200]/Contents 4 0 R/Resources<</Font<</F1 5 0 R>>>>>>endobj\n" +
	"4 0 obj<</Length 60>>stream\nBT /F1 18 Tf 20 100 Td (La palabra clave es MANDARINA) Tj ET\nendstream\nendobj\n" +
	"5 0 obj<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>endobj\ntrailer<</Root 1 0 R>>\n"
