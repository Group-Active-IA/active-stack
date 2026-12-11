import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { ChatAgente } from "./ChatAgente";
import { leerPdfClaude } from "./textoPdf";

vi.mock("./textoPdf", () => ({extraerTextoPdf: vi.fn(), leerPdfClaude: vi.fn()}));

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function chatClaude(idioma: "es" | "en" = "es", details?: {resolvedModel: string}) {
  const fetcher = vi.fn(async (route: string, _?: RequestInit) => {
    if (route.endsWith("/send")) return new Response(null, {status: 204});
    return Response.json({events: [], running: true, dropped: false, details});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial={idioma}><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true, attachments: ["application/pdf", "text/plain"]}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: "claude", agentName: "Claude",
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  return fetcher;
}

async function enviado(fetcher: ReturnType<typeof chatClaude>) {
  fireEvent.click(screen.getByRole("button", {name: "Enviar"}));
  await vi.waitFor(() => expect(fetcher.mock.calls.some(([route]) => route.endsWith("/send"))).toBe(true));
  const [, request] = fetcher.mock.calls.find(([route]) => route.endsWith("/send"))!;
  return JSON.parse(String(request?.body));
}

const pdf = () => new File(["%PDF-"], "informe.pdf", {type: "application/pdf"});

it("muestra las páginas y los tokens del PDF y lo manda entero", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 43});
  const fetcher = chatClaude();
  await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(screen.getByLabelText("Elegir archivos"), {target: {files: [pdf()]}});
  expect(await screen.findByText("43 páginas · unos 133.300 tokens · se vuelve a leer en cada mensaje")).toBeDefined();
  expect(await enviado(fetcher)).toEqual({projectId: "project", id: "chat", text: "",
    attachments: [{name: "informe.pdf", data: "JVBERi0="}]});
});

it("con un modelo anterior a Claude 5 cuenta 2.000 tokens por página y con uno 5.x, 3.100", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValue({paginas: 45});
  chatClaude("es", {resolvedModel: "claude-haiku-4-5"});
  await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(screen.getByLabelText("Elegir archivos"), {target: {files: [pdf()]}});
  expect(await screen.findByText("45 páginas · unos 90.000 tokens · se vuelve a leer en cada mensaje")).toBeDefined();
  cleanup();
  chatClaude("es", {resolvedModel: "claude-haiku-5-5"});
  await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(screen.getByLabelText("Elegir archivos"), {target: {files: [pdf()]}});
  expect(await screen.findByText("45 páginas · unos 139.500 tokens · se vuelve a leer en cada mensaje")).toBeDefined();
  vi.mocked(leerPdfClaude).mockReset();
});

it("con más de 600 páginas avisa que va solo el texto y lo manda marcado", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 1200, texto: "hola"});
  const fetcher = chatClaude();
  await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(screen.getByLabelText("Elegir archivos"), {target: {files: [pdf()]}});
  expect(await screen.findByText("PDF de 1200 páginas: se envía solo el texto, sin imágenes · unos 2 tokens")).toBeDefined();
  expect(await enviado(fetcher)).toEqual({projectId: "project", id: "chat", text: "",
    attachments: [{name: "informe.pdf", data: btoa("hola"), pdfText: true}]});
});

it("lo dice en inglés", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 1});
  chatClaude("en");
  fireEvent.change(await screen.findByLabelText("Choose files"), {target: {files: [pdf()]}});
  expect(await screen.findByText("1 page · about 3,100 tokens · read again with every message")).toBeDefined();
});

it("mientras cuenta las páginas muestra «Leyendo los archivos…» y no deja enviar", async () => {
  let terminar!: (r: {paginas: number}) => void;
  vi.mocked(leerPdfClaude).mockReturnValueOnce(new Promise(r => { terminar = r; }));
  chatClaude();
  await screen.findByRole("textbox", {name: "Mensaje"});
  fireEvent.change(screen.getByLabelText("Elegir archivos"), {target: {files: [pdf()]}});
  expect((await screen.findByRole("status")).textContent).toBe("Leyendo los archivos…");
  terminar({paginas: 3});
  expect(await screen.findByText(/3 páginas/)).toBeDefined();
  expect(screen.queryByText("Leyendo los archivos…")).toBeNull();
});
