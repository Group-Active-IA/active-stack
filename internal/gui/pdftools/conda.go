package pdftools

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/bzip2"
	"context"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// On macOS and Linux Poppler comes from conda-forge. The panel never resolves
// dependencies: locks/<platform>.txt pins micromamba and every package with its
// sha256 and size. The panel downloads exactly those files, checks them, and
// asks micromamba to install them offline into ~/.active-stack/poppler/<version>.
// micromamba is needed because conda packages carry the build path inside and
// must be relocated when installed; it runs with no configuration of the person
// (--no-rc, its own root and HOME) and without network. [revisar]

//go:embed locks/*.txt
var locks embed.FS

const (
	condaChannel    = "https://conda.anaconda.org/conda-forge/"
	maxMicromamba   = 64 << 20
	completeMarker  = ".active-stack-complete"
	micromambaLimit = 10 * time.Minute
)

type lockFile struct {
	url    string
	sha256 string
	size   int64
}

func (f lockFile) name() string { return path.Base(f.url) }

type lock struct {
	micromamba lockFile
	packages   []lockFile
}

func (l lock) total() int64 {
	total := l.micromamba.size
	for _, p := range l.packages {
		total += p.size
	}
	return total
}

// parseLock reads a lock and refuses anything that is not a conda-forge file
// pinned by sha256 and size, so a damaged lock never downloads something else.
func parseLock(text string) (lock, error) {
	var out lock
	seen := map[string]bool{}
	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 4 {
			return lock{}, fmt.Errorf("bad lock line %q", line)
		}
		size, err := strconv.ParseInt(fields[3], 10, 64)
		sum, hexErr := hex.DecodeString(fields[2])
		file := lockFile{url: fields[1], sha256: fields[2], size: size}
		name := file.name()
		if err != nil || size <= 0 || size > 1<<30 || hexErr != nil || len(sum) != 32 || strings.ToLower(fields[2]) != fields[2] ||
			!strings.HasPrefix(file.url, condaChannel) || strings.ContainsAny(file.url, "?#\\ ") ||
			!(strings.HasSuffix(name, ".conda") || strings.HasSuffix(name, ".tar.bz2")) || seen[name] {
			return lock{}, fmt.Errorf("bad lock entry %q", line)
		}
		seen[name] = true
		switch fields[0] {
		case "micromamba":
			if out.micromamba.url != "" || !strings.HasSuffix(name, ".tar.bz2") {
				return lock{}, errors.New("lock needs exactly one micromamba .tar.bz2")
			}
			out.micromamba = file
		case "package":
			out.packages = append(out.packages, file)
		default:
			return lock{}, fmt.Errorf("bad lock kind %q", fields[0])
		}
	}
	if out.micromamba.url == "" || len(out.packages) == 0 {
		return lock{}, errors.New("lock without micromamba or packages")
	}
	return out, nil
}

// condaSource builds the Source of a platform from its embedded lock.
func condaSource(platform, version string) Source {
	raw, err := locks.ReadFile("locks/" + platform + ".txt")
	if err != nil {
		panic(err)
	}
	parsed, err := parseLock(string(raw))
	if err != nil {
		panic(fmt.Sprintf("lock %s: %v", platform, err))
	}
	return Source{
		Lock:        string(raw),
		Size:        parsed.total(),
		Version:     version,
		BinDir:      "bin",
		Executables: []string{"pdftoppm", "pdfinfo"},
	}
}

// installConda downloads and checks every pinned file, then lets micromamba
// install them offline straight into the final folder (conda packages cannot
// be moved after they are installed). The folder counts only once the marker
// is written, so a half install is never used.
func (t *Tools) installConda(ctx context.Context, stage string) error {
	parsed, err := parseLock(t.source.Lock)
	if err != nil {
		return fail(ReasonInstall, err)
	}
	done := new(int64)
	archive := filepath.Join(stage, parsed.micromamba.name())
	if err := t.fetchTo(ctx, parsed.micromamba, archive, done); err != nil {
		return err
	}
	micromamba := filepath.Join(stage, "micromamba")
	if err := extractMicromamba(archive, micromamba); err != nil {
		return fail(ReasonExtract, err)
	}
	pkgs := filepath.Join(stage, "pkgs")
	if err := os.Mkdir(pkgs, 0o700); err != nil {
		return fail(ReasonInstall, err)
	}
	var explicit bytes.Buffer
	explicit.WriteString("@EXPLICIT\n")
	for _, p := range parsed.packages {
		target := filepath.Join(pkgs, p.name())
		if err := t.fetchTo(ctx, p, target, done); err != nil {
			return err
		}
		explicit.WriteString((&url.URL{Scheme: "file", Path: filepath.ToSlash(target)}).String() + "\n")
	}
	spec := filepath.Join(stage, "explicit.txt")
	if err := os.WriteFile(spec, explicit.Bytes(), 0o600); err != nil {
		return fail(ReasonInstall, err)
	}
	dir := t.installDir()
	if err := os.RemoveAll(dir); err != nil {
		return fail(ReasonInstall, err)
	}
	runCtx, cancel := context.WithTimeout(ctx, micromambaLimit)
	defer cancel()
	cmd := exec.CommandContext(runCtx, micromamba, "create", "--yes", "--quiet", "--offline", "--no-rc",
		"--prefix", dir, "--file", spec)
	cmd.Dir = stage
	// Only what micromamba needs: nothing of the person's configuration or PATH.
	cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "HOME=" + stage, "LANG=C",
		"MAMBA_ROOT_PREFIX=" + filepath.Join(stage, "root"), "CONDA_PKGS_DIRS=" + filepath.Join(stage, "root", "pkgs")}
	var output limitedBuffer
	cmd.Stdout, cmd.Stderr = &output, &output
	if err := cmd.Run(); err != nil {
		_ = os.RemoveAll(dir)
		return fail(ReasonInstall, fmt.Errorf("micromamba: %w: %s", err, output.String()))
	}
	for _, name := range t.source.Executables {
		if info, err := os.Lstat(filepath.Join(dir, t.source.BinDir, name)); err != nil || !info.Mode().IsRegular() {
			_ = os.RemoveAll(dir)
			return fail(ReasonInstall, fmt.Errorf("%s missing after the install", name))
		}
	}
	if err := os.WriteFile(filepath.Join(dir, completeMarker), nil, 0o600); err != nil {
		_ = os.RemoveAll(dir)
		return fail(ReasonInstall, err)
	}
	return nil
}

// fetchTo downloads one pinned file into a new file at target.
func (t *Tools) fetchTo(ctx context.Context, f lockFile, target string, done *int64) error {
	file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fail(ReasonInstall, err)
	}
	err = t.fetch(ctx, f.url, f.sha256, f.size, file, done)
	if cerr := file.Close(); err == nil && cerr != nil {
		err = fail(ReasonInstall, cerr)
	}
	return err
}

// extractMicromamba writes bin/micromamba of the package to target, executable.
// Nothing else of the archive is written.
func extractMicromamba(archive, target string) error {
	in, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer in.Close()
	tr := tar.NewReader(bzip2.NewReader(in))
	for entries := 0; entries < maxEntries; entries++ {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if path.Clean(header.Name) != "bin/micromamba" {
			continue
		}
		if header.Typeflag != tar.TypeReg || header.Size <= 0 || header.Size > maxMicromamba {
			return errors.New("bin/micromamba is not a regular file of a sensible size")
		}
		out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o700)
		if err != nil {
			return err
		}
		n, err := io.Copy(out, io.LimitReader(tr, maxMicromamba+1))
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err == nil && n != header.Size {
			err = errors.New("bin/micromamba is truncated")
		}
		return err
	}
	return errors.New("bin/micromamba missing from the package")
}

// limitedBuffer keeps the first 4 KiB of micromamba's output for the error.
type limitedBuffer struct{ bytes.Buffer }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := 4096 - b.Len(); room > 0 {
		b.Buffer.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}
