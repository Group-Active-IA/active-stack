import { globSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { zipSync, type Zippable } from "fflate";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import type { Plugin } from "vite";
import { defineConfig } from "vitest/config";
import { consultaBreakpoint } from "./src/styles/breakpoints.ts";

// Vite vacía dist antes de compilar. Se conserva el marcador versionado
// del directorio de salida para que Git no vea cambios.
function marcadorDist(): Plugin {
  return {
    name: "active-stack-marcador-dist",
    apply: "build",
    closeBundle() {
      writeFileSync(fileURLToPath(new URL("./dist/.gitkeep", import.meta.url)), "");
    },
  };
}

const dist = fileURLToPath(new URL("./dist/", import.meta.url));
const salida = new URL("./bundle/frontend.zip", import.meta.url);

// La fecha DOS del ZIP se construye en hora local. Estos campos son iguales
// en cualquier zona horaria y se omiten las marcas de tiempo del filesystem.
const fechaZip = new Date(1980, 0, 1);

function paqueteEmbebido(): Plugin {
  return {
    name: "active-stack-paquete-embebido",
    apply: "build",
    writeBundle() {
      const archivos: Zippable = {};
      for (const ruta of globSync("**/*", { cwd: dist }).sort()) {
        const absoluta = join(dist, ruta);
        if (!statSync(absoluta).isFile()) continue;
        const nombre = ruta.replaceAll("\\", "/");
        const comprimido = /\.(?:woff2|png|webp|jpg|jpeg)$/i.test(nombre);
        archivos[nombre] = [
          readFileSync(absoluta),
          { level: comprimido ? 0 : 9, mtime: fechaZip },
        ];
      }
      writeFileSync(salida, zipSync(archivos));
    },
  };
}

export default defineConfig({
  // Rutas relativas: el binario puede servir la interfaz desde cualquier prefijo.
  base: "./",
  plugins: [react(), tailwindcss(), paqueteEmbebido(), marcadorDist()],
  css: {
    postcss: {
      plugins: [{
        postcssPlugin: "active-stack-breakpoints",
        AtRule: {
          media(regla) {
            const consulta = consultaBreakpoint(regla.params);
            if (consulta) regla.params = consulta;
          },
        },
      }],
    },
  },
  // El CSS global importa design-system/tokens.css, que está fuera de web/.
  server: { fs: { allow: [".."] } },
  build: {
    // La CSP del servidor local permite recursos del mismo origen.
    assetsInlineLimit: 0,
    outDir: "dist",
    emptyOutDir: true,
  },
  test: {
    environment: "jsdom",
    setupFiles: ["./src/pruebas/entornoJsdom.ts"],
    // axe recorre el DOM completo y en una máquina cargada puede pasar los 5 s por defecto.
    testTimeout: 30_000,
  },
});
