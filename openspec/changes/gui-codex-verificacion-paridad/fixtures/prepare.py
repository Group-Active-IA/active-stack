"""Prepare byte-identical inputs and two independent Git projects for GUI-44."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import struct
import subprocess
import tempfile
import zlib

PNG_SIZE = (192, 108)
VIOLET = bytes((131, 48, 176))
GREEN = bytes((37, 149, 82))
WHITE = bytes((255, 255, 255))


def sample_png():
    def pixel(x, y):
        if (x - 48) ** 2 + (y - 54) ** 2 <= 26 ** 2:
            return VIOLET
        if 108 <= x < 166 and 33 <= y < 75:
            return GREEN
        return WHITE

    def chunk(name, data):
        return struct.pack(">I", len(data)) + name + data + struct.pack(">I", zlib.crc32(name + data))

    width, height = PNG_SIZE
    header = struct.pack(">IIBBBBB", width, height, 8, 2, 0, 0, 0)
    rows = b"".join(b"\x00" + b"".join(pixel(x, y) for x in range(width)) for y in range(height))
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", header) + chunk(b"IDAT", zlib.compress(rows)) + chunk(b"IEND", b"")


def sample_pdf():
    text = b"BT /F1 16 Tf 40 64 Td (Clave: CEDRO-5942) Tj ET"
    objects = (
        b"<< /Type /Catalog /Pages 2 0 R >>",
        b"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
        b"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 120] /Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>",
        b"<< /Length %d >>\nstream\n%s\nendstream" % (len(text), text),
        b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
    )
    raw = bytearray(b"%PDF-1.4\n")
    offsets = []
    for index, obj in enumerate(objects, 1):
        offsets.append(len(raw))
        raw += b"%d 0 obj\n%s\nendobj\n" % (index, obj)
    xref = len(raw)
    raw += b"xref\n0 6\n0000000000 65535 f \n" + b"".join(b"%010d 00000 n \n" % start for start in offsets)
    raw += b"trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n" % xref
    return bytes(raw)


def prepare(output):
    executable = shutil.which("git")
    if executable is None:
        raise SystemExit("Git is required to prepare the two disposable repositories.")
    home = output / "git-profile"
    home.mkdir()
    # The fixture uses local Git only and ignores configured templates, hooks and identities.
    env = {key: os.environ[key] for key in ("PATH", "SystemRoot", "WINDIR", "ComSpec") if key in os.environ}
    env.update({
        "HOME": str(home), "USERPROFILE": str(home), "GIT_CONFIG_GLOBAL": os.devnull,
        "GIT_CONFIG_NOSYSTEM": "1", "GIT_TERMINAL_PROMPT": "0", "LC_ALL": "C",
        "GIT_AUTHOR_NAME": "GUI-44 Fixture", "GIT_AUTHOR_EMAIL": "gui44@example.invalid",
        "GIT_COMMITTER_NAME": "GUI-44 Fixture", "GIT_COMMITTER_EMAIL": "gui44@example.invalid",
        "GIT_AUTHOR_DATE": "2026-12-09T00:00:00+00:00", "GIT_COMMITTER_DATE": "2026-12-09T00:00:00+00:00",
    })

    def git(*arguments, cwd=output):
        return subprocess.check_output(
            [executable, "-c", "core.autocrlf=false", *arguments], cwd=cwd, env=env, text=True,
            stderr=subprocess.PIPE,
        ).strip()

    inputs = output / "entradas"
    inputs.mkdir()
    samples = {"muestra.txt": b"ORQUIDEA-6831\n", "muestra.pdf": sample_pdf(), "muestra.png": sample_png()}
    for name, data in samples.items():
        (inputs / name).write_bytes(data)

    base = output / "origen"
    base.mkdir()
    git("init", "--template=", "--initial-branch=main", cwd=base)
    git("commit", "--allow-empty", "-m", "GUI-44 initial fixture", cwd=base)
    (base / "lectura.txt").write_bytes(b"AZAFRAN-2684\n")
    git("add", "lectura.txt", cwd=base)
    git("commit", "-m", "Add synthetic reading sample", cwd=base)
    revision = git("rev-parse", "HEAD", cwd=base)
    projects = {}
    for application in ("active-stack", "codex-desktop"):
        project = output / application
        git("clone", "--template=", "--no-hardlinks", str(base), str(project))
        git("remote", "remove", "origin", cwd=project)
        if git("rev-parse", "HEAD", cwd=project) != revision or git("status", "--porcelain", cwd=project):
            raise RuntimeError("The disposable Git projects differ from the frozen fixture.")
        projects[application] = str(project)

    manifest = {
        "inputs": str(inputs), "projects": projects, "revision": revision,
        "sha256": {name: hashlib.sha256(data).hexdigest() for name, data in samples.items()},
    }
    (output / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")
    return manifest


if __name__ == "__main__":
    output = Path(tempfile.mkdtemp(prefix="gui44-paridad-")).resolve()
    print(json.dumps(prepare(output), indent=2))
