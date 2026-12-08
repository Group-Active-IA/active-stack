import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { partirDiff, RevisionChat } from "./RevisionChat";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const DIFF = "diff --git a/src/turnos.tsx b/src/turnos.tsx\nindex 1..2 100644\n--- a/src/turnos.tsx\n+++ b/src/turnos.tsx\n@@ -1 +1 @@\n-const dias = 5\n+const dias = 7\n";

it("separa el diff por archivo y clasifica las líneas", () => {
  const [archivo] = partirDiff(DIFF);
  expect(archivo.nombre).toBe("src/turnos.tsx");
  expect(archivo.lineas.map(l => l.tipo)).toEqual(["resto", "menos", "mas", "resto"]);
});

it("muestra la revisión como texto, sin interpretar HTML", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({available: true, diff: DIFF.replace("dias = 7", "<img src=x onerror=alert(1)>")})));
  const {container} = render(<ProveedorIdioma inicial="es"><RevisionChat projectId="p" id="c" trabajando={false} /></ProveedorIdioma>);
  expect(await screen.findByText("src/turnos.tsx")).toBeDefined();
  expect(container.querySelector("img")).toBeNull();
  expect(screen.getByText(/onerror=alert/)).toBeDefined();
});

it("explica cuando no hay git para comparar", async () => {
  vi.stubGlobal("fetch", vi.fn(async () => Response.json({available: false, diff: ""})));
  render(<ProveedorIdioma inicial="es"><RevisionChat projectId="p" id="c" trabajando={false} /></ProveedorIdioma>);
  expect(await screen.findByText(/no usa git o todavía no tiene commits/)).toBeDefined();
});
