# Listas fijas de Poppler para macOS y Linux

Cada archivo `<plataforma>.txt` fija, con su sha256 y su tamaño, el programa `micromamba` y los paquetes de conda-forge que instalan Poppler en esa plataforma. El panel no resuelve dependencias: baja exactamente estos archivos, los verifica y le pide a micromamba que los instale sin conexión.

Formato, una entrada por línea: `micromamba <url> <sha256> <bytes>` (una vez) y `package <url> <sha256> <bytes>`. Las líneas con `#` son comentarios.

Para regenerarlas (por ejemplo, al subir de versión), con Docker:

```sh
docker run --rm -v "$PWD:/out" mambaorg/micromamba:latest bash -c '
for p in linux-64 linux-aarch64 osx-64 osx-arm64; do
  CONDA_OVERRIDE_OSX=12.0 CONDA_OVERRIDE_GLIBC=2.28 micromamba create --dry-run --json -y -p /tmp/e-$p \
    -c conda-forge --override-channels --platform $p poppler=<versión> > /out/poppler-$p.json
  CONDA_OVERRIDE_OSX=12.0 micromamba create --dry-run --json -y -p /tmp/m-$p \
    -c conda-forge --override-channels --platform $p micromamba=<versión> > /out/mm-$p.json
done'
```

y de cada JSON tomar `actions.LINK` (`url`, `sha256`, `size`; de `mm-*.json` solo la entrada `micromamba`). Después, actualizar `Version` en `sources` de `pdftools.go`.
