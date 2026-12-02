import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import cambios from "../../../CHANGES.md?raw";
import reglas from "../../../docs/reglas-para-trabajar-en-la-ui.md?raw";
import propuesta from "../../../docs/gui/propuesta.md?raw";
import { ProveedorIdioma } from "../i18n/idioma";
import { DocumentosProyecto } from "./DocumentosProyecto";
import { renderizarDiagrama, svgProyecto } from "./diagramaProyecto";
import { destinoMarkdown, progresoMarkdown } from "./markdownProyecto";

const showModal = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "showModal");
const close = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, "close");
beforeEach(() => {
  Object.defineProperties(HTMLDialogElement.prototype, {
    showModal: { configurable: true, value(this: HTMLDialogElement) { this.open = true; } },
    close: { configurable: true, value(this: HTMLDialogElement) { this.open = false; } },
  });
});
afterEach(() => {
  cleanup();
  if (showModal) Object.defineProperty(HTMLDialogElement.prototype, "showModal", showModal);
  else Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  if (close) Object.defineProperty(HTMLDialogElement.prototype, "close", close);
  else Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
});

describe("lector de documentos", () => {
  it("abre el archivo de tareas, muestra el progreso y remueve HTML y medios externos", async () => {
    const path = "openspec/changes/demo/tasks.md";
    const markdown = [
      "# Tareas de la entrega", "", "- [x] Preparación", "- [ ] Verificación", "",
      "<script>alert(1)</script>", "", "![Imagen remota](https://example.com/pixel.png)", "",
      "[Roadmap externo](https://example.com/roadmap)", "",
      "[Destino rechazado](javascript:alert%281%29)",
    ].join("\n");
    const enviar = vi.fn()
      .mockResolvedValueOnce(Response.json({ files: [{ path: "README.md" }, { path }], truncated: false }))
      .mockResolvedValueOnce(Response.json({ path, markdown }));
    const { container } = render(<ProveedorIdioma inicial="es">
      <DocumentosProyecto project="registered-project" enviar={enviar} />
    </ProveedorIdioma>);
    expect(await screen.findByRole("heading", { name: "Tareas de la entrega" })).toBeDefined();
    expect(screen.getByRole("progressbar", { name: "1 de 2 tareas completas" })).toBeDefined();
    expect(container.querySelector("article script, article img, article a")).toBeNull();
    expect(screen.queryByRole("button", { name: "Destino rechazado" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Roadmap externo" }));
    expect(screen.getByRole("dialog").textContent).toContain("https://example.com/roadmap");
    expect(screen.getByRole("link", { name: "Abrir enlace" }).getAttribute("rel")).toBe("noopener noreferrer");
    fireEvent.click(screen.getByRole("button", { name: "Volver" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(enviar.mock.calls[0]?.[0]).toBe("/api/v1/projects/registered-project/documents");
  });

  it("muestra el SVG generado del Mermaid dentro de Markdown y conserva la fuente", async () => {
    const path = "README.md";
    const diagram = "flowchart LR\nA[Preparación] --> B[Verificación]";
    const fence = String.fromCharCode(96).repeat(3);
    const enviar = vi.fn()
      .mockResolvedValueOnce(Response.json({ files: [{ path }], truncated: false }))
      .mockResolvedValueOnce(Response.json({ path, markdown: `${fence}mermaid\n${diagram}\n${fence}` }));
    const { container } = render(<ProveedorIdioma inicial="es"><DocumentosProyecto project="id" enviar={enviar} /></ProveedorIdioma>);
    await waitFor(() => expect(container.querySelector("figure svg")).not.toBeNull());
    expect(container.querySelector("figure svg style, figure svg foreignObject")).toBeNull();
    expect(screen.getByText("Ver fuente Mermaid")).toBeDefined();
  });

  it("cuenta únicamente tareas GFM y acota enlaces internos a los documentos listados", () => {
    const fence = String.fromCharCode(96).repeat(3);
    expect(progresoMarkdown(`- [x] Real\n- [ ] Pendiente\n\n${fence}md\n- [x] Fuente\n${fence}`).total).toBe(2);
    const paths = new Set(["README.md"]);
    expect(destinoMarkdown("../README.md", "docs/index.md", paths)).toEqual({ tipo: "documento", ruta: "README.md" });
    expect(destinoMarkdown("../../README.md", "docs/index.md", paths)).toBeUndefined();
    for (const url of ["file:///tmp/example", "https://name:password@example.org/", "//example.org/", "data:text/html,hi"]) {
      expect(destinoMarkdown(url, "README.md", paths)).toBeUndefined();
    }
  });
});

describe("Mermaid local", () => {
  it("renderiza el árbol real de dependencias de CHANGES.md", async () => {
    const fuente = cambios.match(new RegExp(String.fromCharCode(96).repeat(3) + "mermaid\\n([\\s\\S]*?)" + String.fromCharCode(96).repeat(3)))?.[1];
    expect(fuente).toBeTruthy();
    const svg = await renderizarDiagrama(fuente!, "roadmap");
    expect(svg?.querySelectorAll("text").length).toBeGreaterThan(10);
    expect(svg?.querySelector("[marker-end]")?.getAttribute("marker-end")).toMatch(/^url\(#roadmap-/);
    expect(svg?.querySelector("style")).toBeNull();
  });

  it("dibuja otros tipos presentes en las reglas y la propuesta", async () => {
    const fence = String.fromCharCode(96).repeat(3);
    const fuenteGit = reglas.split(fence + "mermaid\n")[1]!.split(fence)[0]!;
    const svgGit = await renderizarDiagrama(fuenteGit, "git");
    expect(svgGit?.querySelectorAll(".dg-git-lane").length).toBeGreaterThan(2);
    for (const header of ["sequenceDiagram", "stateDiagram-v2"]) {
      const fuente = propuesta.split(fence + "mermaid\n").slice(1).find(text => text.startsWith(header))!.split(fence)[0]!;
      expect((await renderizarDiagrama(fuente, "fixture"))?.querySelectorAll("text").length).toBeGreaterThan(0);
    }
  });

  it("mantiene como fuente los tipos fuera de alcance y quita elementos activos del SVG", async () => {
    expect(await renderizarDiagrama("pie\nA: 1", "pie")).toBeNull();
    const svg = svgProyecto('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><rect width="20" height="20" fill="url(https://example.org/paint)" onclick="alert(0)"/><image href="https://example.org/image"/></svg>', "safe");
    const rect = svg?.querySelector("rect");
    expect(rect).toBeDefined();
    expect(rect?.hasAttribute("fill")).toBe(false);
    expect(rect?.hasAttribute("onclick")).toBe(false);
    expect(svg?.querySelector("image")).toBeNull();
  });
});
