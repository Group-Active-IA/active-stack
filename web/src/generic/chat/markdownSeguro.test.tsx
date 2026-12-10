import { cleanup, render, screen, waitFor } from "@testing-library/react";
import Markdown from "react-markdown";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../../i18n/idioma";
import { componentesMarkdown, ContextoMedia, idMedia, imagenPermitida, transformarUrl } from "./markdownSeguro";

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

const PNG = "data:image/png;base64,iVBORw0KGgo=";
const montar = (md: string) => render(<ProveedorIdioma inicial="es"><ContextoMedia.Provider value={{projectId: "p", chatId: "c"}}>
  <Markdown skipHtml components={componentesMarkdown} urlTransform={transformarUrl}>{md}</Markdown></ContextoMedia.Provider></ProveedorIdioma>);

it("permite solo data:image de la lista y el endpoint local, nunca https ni svg", () => {
  expect(imagenPermitida(PNG)).toBe(true);
  expect(imagenPermitida("data:image/svg+xml;base64,AAAA")).toBe(false);
  expect(imagenPermitida("data:text/html;base64,AAAA")).toBe(false);
  expect(imagenPermitida("https://evil.example/x.png")).toBe(false);
  expect(idMedia("/api/v1/chat/media?id=abc123&chat=otro")).toBe("abc123");
  expect(idMedia("/api/v1/chat/media?id=../x")).toBeNull();
});

it("una imagen data: permitida se muestra y una https remota queda como texto alternativo", () => {
  const {container} = montar(`![mi png](${PNG}) y ![remota](https://evil.example/a.png)`);
  expect(container.querySelectorAll("img").length).toBe(1);
  expect(screen.getByAltText("mi png")).toBeDefined();
  expect(screen.getByText("remota")).toBeDefined();
});

it("la imagen del endpoint se baja con la sesión y se muestra desde un blob", async () => {
  const pedido = vi.fn(async () => new Response(new Blob(["x"], {type: "image/png"})));
  vi.stubGlobal("fetch", pedido);
  vi.stubGlobal("URL", Object.assign(URL, {createObjectURL: () => "blob:local", revokeObjectURL: () => {}}));
  montar("![captura](/api/v1/chat/media?id=abc)");
  await waitFor(() => expect(screen.getByAltText("captura").getAttribute("src")).toBe("blob:local"));
  expect(String((pedido.mock.calls[0] as unknown[])[0])).toContain("projectId=p&chat=c&id=abc");
});
