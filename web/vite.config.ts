import { writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import react from "@vitejs/plugin-react";
import type { Plugin } from "vite";
import { defineConfig } from "vitest/config";

// Vite vacía dist antes de compilar y borraría dist/.gitkeep, el marcador
// versionado que necesita go:embed en un clon limpio. Se vuelve a escribir
// igual (vacío) al terminar, para que Git no vea cambios.
function marcadorDist(): Plugin {
  return {
    name: "active-stack-marcador-dist",
    apply: "build",
    closeBundle() {
      writeFileSync(fileURLToPath(new URL("./dist/.gitkeep", import.meta.url)), "");
    },
  };
}

export default defineConfig({
  // Rutas relativas: el binario puede servir la interfaz desde cualquier prefijo.
  base: "./",
  plugins: [react(), marcadorDist()],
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
    // axe recorre el DOM completo y en una máquina cargada puede pasar los 5 s por defecto.
    testTimeout: 30_000,
  },
});
