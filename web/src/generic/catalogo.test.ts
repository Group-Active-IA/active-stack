import { describe, expect, it, vi } from "vitest";
import { cargarCatalogo, entradasCatalogo } from "./catalogo";

const texto = { es: "Descripción", en: "Description" };
const arnes = {
  id: "arnes-nuevo", name: "Arnés nuevo", description: texto,
  longDescription: texto, type: "tipo-futuro", scope: "global",
  allAgents: true, agents: [], installModes: [], dependsOn: [], thirdParty: false,
};
const starter = {
  id: "starter", name: "Starter", description: texto, longDescription: texto,
  harnesses: ["arnes-nuevo"], includes: [], mcpNames: [],
};
const datos = { schemaVersion: 1, harnesses: [arnes], starters: [starter] };

describe("catálogo web", () => {
  it("carga el contrato autenticado y conserva un tipo desconocido", async () => {
    const pedir = vi.fn<typeof fetch>().mockResolvedValue(Response.json(datos));
    const catalogo = await cargarCatalogo(pedir);
    expect(pedir).toHaveBeenCalledWith("/api/v1/catalog", expect.objectContaining({ credentials: "same-origin", redirect: "error", signal: undefined }));
    expect(entradasCatalogo(catalogo)).toEqual([
      { ...arnes, grupo: "arnes" },
      { ...starter, grupo: "starter", type: "starter" },
    ]);
    expect(entradasCatalogo(catalogo, "tipo-futuro")).toEqual([{ ...arnes, grupo: "arnes" }]);
  });

  it("distingue error de HTTP, contrato inválido y catálogo vacío", async () => {
    const pedir = vi.fn<typeof fetch>();
    pedir.mockResolvedValueOnce(new Response("", { status: 401 }));
    await expect(cargarCatalogo(pedir)).rejects.toThrow("HTTP 401");
    pedir.mockResolvedValueOnce(Response.json({ ...datos, schemaVersion: 2 }));
    await expect(cargarCatalogo(pedir)).rejects.toThrow("Contrato de catálogo inválido");
    pedir.mockResolvedValueOnce(Response.json({ ...datos, harnesses: [{ ...arnes, agents: null }] }));
    await expect(cargarCatalogo(pedir)).rejects.toThrow("Contrato de catálogo inválido");
    pedir.mockResolvedValueOnce(Response.json({ schemaVersion: 1, harnesses: [], starters: [] }));
    expect(entradasCatalogo(await cargarCatalogo(pedir))).toEqual([]);
  });
});
