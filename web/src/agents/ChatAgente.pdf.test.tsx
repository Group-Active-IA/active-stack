import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { ChatAgente } from "./ChatAgente";
import type { EstadoComplementoPdf } from "./chatApi";
import { leerPdfClaude } from "./textoPdf";

vi.mock("./textoPdf", () => ({extraerTextoPdf: vi.fn(), leerPdfClaude: vi.fn()}));

beforeEach(() => vi.mocked(leerPdfClaude).mockReset());
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

type Servidor = {complemento: EstadoComplementoPdf; subidas: {kind: string; name: string; cuerpo: unknown}[]; falla?: {status: number; body?: object}; bloquear?: Promise<void>};

function chatClaude({idioma = "es", agente = "claude", nombre = "Claude", localFiles = agente === "claude" || agente === "codex", detalles, complemento = {state: "ready"}, falla, bloquear}: {
  idioma?: "es" | "en"; agente?: string; nombre?: string; localFiles?: boolean; detalles?: {resolvedModel: string}; complemento?: EstadoComplementoPdf;
  falla?: Servidor["falla"]; bloquear?: Promise<void>;
} = {}) {
  const servidor: Servidor = {complemento, subidas: [], falla, bloquear};
  let n = 0;
  const fetcher = vi.fn(async (route: string, init?: RequestInit) => {
    if (route.endsWith("/send")) return new Response(null, {status: 204});
    if (route.includes("/pdf-support")) {
      if (init?.method === "POST") servidor.complemento = {state: "downloading", progress: 25};
      else if (servidor.complemento.state === "downloading" && (servidor.complemento.progress ?? 0) >= 90) servidor.complemento = {state: "ready"};
      return Response.json(servidor.complemento);
    }
    if (route.includes("/upload?")) {
      await servidor.bloquear;
      if (servidor.falla) return Response.json(servidor.falla.body ?? {}, {status: servidor.falla.status});
      const params = new URL(route, "http://x").searchParams;
      servidor.subidas.push({kind: params.get("kind")!, name: params.get("name")!, cuerpo: init?.body});
      return Response.json({fileId: `f${++n}`, name: params.get("name"), bytes: 1});
    }
    return Response.json({events: [], running: true, dropped: false, details: detalles});
  });
  vi.stubGlobal("fetch", fetcher);
  render(<ProveedorIdioma inicial={idioma}><ChatAgente visible suspendida={false}
    perfil={{chat: true, approvals: true, diff: true, attachments: ["application/pdf", "text/plain"], localFiles}}
    sesion={{kind: "chat", id: "chat", projectId: "project", agent: agente, agentName: nombre,
      directory: "/project", running: true}}
    onSendInitial={() => {}} onStop={() => {}} /></ProveedorIdioma>);
  return {fetcher, servidor};
}

async function enviado(fetcher: ReturnType<typeof chatClaude>["fetcher"]) {
  fireEvent.click(screen.getByRole("button", {name: "Enviar"}));
  await vi.waitFor(() => expect(fetcher.mock.calls.some(([route]) => route.endsWith("/send"))).toBe(true));
  const [, request] = fetcher.mock.calls.find(([route]) => route.endsWith("/send"))!;
  return JSON.parse(String(request?.body));
}

const pdf = () => new File(["%PDF-"], "informe.pdf", {type: "application/pdf"});
async function adjuntar(archivo = pdf()) {
  await screen.findByRole("textbox", {name: "Mensaje"});
  // El estado del complemento llega antes de adjuntar.
  await new Promise(r => setTimeout(r, 30));
  fireEvent.change(screen.getByLabelText("Elegir archivos"), {target: {files: [archivo]}});
}

it("sube el PDF (kind=pdf, cuerpo binario), muestra su estado y manda solo su id en uploads", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 7});
  const {fetcher, servidor} = chatClaude({complemento: {state: "ready"}});
  await adjuntar();
  expect(await screen.findByText("7 páginas · Claude lo lee entero · unos 21.700 tokens · Listo")).toBeDefined();
  expect(servidor.subidas).toHaveLength(1);
  expect(servidor.subidas[0]).toMatchObject({kind: "pdf", name: "informe.pdf"});
  expect(servidor.subidas[0]!.cuerpo).toBeInstanceOf(File);
  const [ruta, request] = fetcher.mock.calls.find(([route]) => route.includes("/upload?"))!;
  expect(ruta).toContain("projectId=project");
  expect(ruta).toContain("id=chat");
  expect((request?.headers as Headers).get("Content-Type")).toBe("application/octet-stream");
  expect(await enviado(fetcher)).toEqual({projectId: "project", id: "chat", text: "",
    uploads: [{fileId: "f1", pages: 7}]});
});

it("con más de 100 páginas sube también el texto (kind=text) y manda los dos ids", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 150, texto: "hola mundo"});
  const {fetcher, servidor} = chatClaude();
  await adjuntar();
  expect(await screen.findByText("150 páginas · Claude busca en el texto completo y abre solo las páginas que necesita · Listo")).toBeDefined();
  expect(servidor.subidas.map(x => x.kind)).toEqual(["text", "pdf"]);
  expect(await enviado(fetcher)).toEqual({projectId: "project", id: "chat", text: "",
    uploads: [{fileId: "f2", textFileId: "f1", pages: 150}]});
});

it("de 11 a 100 páginas dice que Claude lo lee por partes", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 43});
  chatClaude();
  await adjuntar();
  expect(await screen.findByText("43 páginas · Claude lo lee por partes, hasta 20 páginas por vez · Listo")).toBeDefined();
});

it("no deja enviar mientras sube", async () => {
  let soltar!: () => void;
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 2});
  const {fetcher} = chatClaude({bloquear: new Promise<void>(r => { soltar = r; })});
  await adjuntar();
  expect(await screen.findByText(/Subiendo…/)).toBeDefined();
  expect((screen.getByRole("button", {name: "Enviar"}) as HTMLButtonElement).disabled).toBe(true);
  soltar();
  await screen.findByText(/· Listo/);
  expect((screen.getByRole("button", {name: "Enviar"}) as HTMLButtonElement).disabled).toBe(false);
  expect(fetcher.mock.calls.some(([route]) => route.endsWith("/send"))).toBe(false);
});

it("413 explica el tope, deja el adjunto en error sin poder enviar y quitarlo lo libera", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 2});
  chatClaude({falla: {status: 413, body: {code: "too_large", limit: 50 << 20}}});
  await adjuntar();
  expect(await screen.findByText("«informe.pdf» supera el máximo de 50 MB por PDF y no se pudo subir.")).toBeDefined();
  expect(screen.getByText(/No se pudo subir$/)).toBeDefined();
  expect((screen.getByRole("button", {name: "Enviar"}) as HTMLButtonElement).disabled).toBe(true);
  fireEvent.click(screen.getByRole("button", {name: "Quitar informe.pdf"}));
  fireEvent.change(screen.getByRole("textbox", {name: "Mensaje"}), {target: {value: "hola"}});
  expect((screen.getByRole("button", {name: "Enviar"}) as HTMLButtonElement).disabled).toBe(false);
});

it("409 unsupported dice que el chat no puede leer archivos", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 2});
  chatClaude({falla: {status: 409, body: {code: "unsupported"}}});
  await adjuntar();
  expect(await screen.findByText("Este chat no puede leer archivos, así que «informe.pdf» no se pudo subir.")).toBeDefined();
});

it("rechaza al adjuntar un PDF de más de 100 MiB, con el tope, sin subir nada", async () => {
  const {servidor} = chatClaude();
  await adjuntar(new File([new Uint8Array((100 << 20) + 1)], "enorme.pdf", {type: "application/pdf"}));
  expect(await screen.findByText("«enorme.pdf» es demasiado grande (máximo 100 MB por PDF).")).toBeDefined();
  expect(servidor.subidas).toHaveLength(0);
  expect(leerPdfClaude).not.toHaveBeenCalled();
});

it("con el complemento faltante avisa, ofrece instalar y muestra el progreso hasta que termina", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValue({paginas: 3, texto: "texto"});
  const {servidor} = chatClaude({complemento: {state: "missing"}});
  await screen.findByRole("textbox", {name: "Mensaje"});
  await vi.waitFor(() => expect(vi.mocked(fetch)).toHaveBeenCalled());
  await adjuntar();
  expect(await screen.findByText(/Claude va a leer solo el texto de este PDF.*complemento de lectura de PDF/)).toBeDefined();
  expect(screen.queryByText(/pdftoppm|Poppler/i)).toBeNull();
  // Sin complemento el texto viaja junto al PDF.
  await vi.waitFor(() => expect(servidor.subidas.map(x => x.kind)).toEqual(["text", "pdf"]));
  fireEvent.click(screen.getByRole("button", {name: "Instalar"}));
  expect(await screen.findByText(/Instalando el complemento de lectura de PDF… 25 %/)).toBeDefined();
  // Mientras se instala no habla de cómo lo lee Claude ni dice «Listo», y no deja enviar.
  expect(screen.getByText("3 páginas · Esperando el complemento…")).toBeDefined();
  expect(screen.queryByText(/solo el texto|· Listo/)).toBeNull();
  expect((screen.getByRole("button", {name: "Enviar"}) as HTMLButtonElement).disabled).toBe(true);
  servidor.complemento = {state: "downloading", progress: 95};
  await vi.waitFor(() => expect(screen.queryByText(/Instalando/)).toBeNull(), {timeout: 4000});
  expect(screen.queryByRole("button", {name: "Instalar"})).toBeNull();
  expect(await screen.findByText(/· Listo/)).toBeDefined();
  expect((screen.getByRole("button", {name: "Enviar"}) as HTMLButtonElement).disabled).toBe(false);
}, 10000);

it("si la instalación falló ofrece Reintentar; si el sistema no la admite, lo explica sin botón", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValue({paginas: 3, texto: "texto"});
  chatClaude({complemento: {state: "failed", reason: "network"}});
  await adjuntar();
  expect(await screen.findByText(/No se pudo instalar el complemento de lectura de PDF/)).toBeDefined();
  expect(screen.getByRole("button", {name: "Reintentar"})).toBeDefined();
  cleanup();
  chatClaude({complemento: {state: "unsupported"}});
  await adjuntar();
  expect(await screen.findByText(/todavía no se puede instalar automáticamente/)).toBeDefined();
  expect(screen.queryByRole("button", {name: /Instalar|Reintentar/})).toBeNull();
});

it("con el complemento listo no muestra el aviso", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 3});
  chatClaude({complemento: {state: "ready"}});
  await adjuntar();
  await screen.findByText(/· Listo/);
  expect(screen.queryByText(/complemento de lectura/)).toBeNull();
});

it("un chat sin archivos locales no consulta el complemento ni sube nada", async () => {
  const {fetcher} = chatClaude({agente: "codex", localFiles: false});
  await screen.findByRole("textbox", {name: "Mensaje"});
  expect(fetcher.mock.calls.some(([route]) => route.includes("/pdf-support"))).toBe(false);
});

it("con un modelo anterior a Claude 5 cuenta 2.000 tokens por página y con uno 5.x, 3.100", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValue({paginas: 5});
  chatClaude({detalles: {resolvedModel: "claude-haiku-4-5"}});
  await adjuntar();
  expect(await screen.findByText("5 páginas · Claude lo lee entero · unos 10.000 tokens · Listo")).toBeDefined();
  cleanup();
  chatClaude({detalles: {resolvedModel: "claude-haiku-5-5"}});
  await adjuntar();
  expect(await screen.findByText("5 páginas · Claude lo lee entero · unos 15.500 tokens · Listo")).toBeDefined();
});

it("lo dice en inglés", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 1});
  chatClaude({idioma: "en"});
  await screen.findByRole("textbox", {name: "Message"});
  fireEvent.change(await screen.findByLabelText("Choose files"), {target: {files: [pdf()]}});
  expect(await screen.findByText("1 page · Claude reads it whole · about 3,100 tokens · Ready")).toBeDefined();
});

it("mientras cuenta las páginas muestra «Leyendo los archivos…» y no deja enviar", async () => {
  let terminar!: (r: {paginas: number}) => void;
  vi.mocked(leerPdfClaude).mockReturnValueOnce(new Promise(r => { terminar = r; }));
  chatClaude();
  await adjuntar();
  expect((await screen.findByText("Leyendo los archivos…")).textContent).toBe("Leyendo los archivos…");
  terminar({paginas: 3});
  expect(await screen.findByText(/3 páginas/)).toBeDefined();
  expect(screen.queryByText("Leyendo los archivos…")).toBeNull();
});

it("un PDF escaneado sin complemento espera, avisa, bloquea el envío y al quedar listo se sube solo", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce("pdfSinTexto").mockResolvedValue({paginas: 4});
  const {servidor} = chatClaude({complemento: {state: "missing"}});
  await screen.findByRole("textbox", {name: "Mensaje"});
  await adjuntar();
  expect(await screen.findByText(/Este PDF no tiene texto seleccionable.*solo puede leerlo con el complemento de lectura de PDF/)).toBeDefined();
  expect(screen.getByText(/Necesita el complemento/)).toBeDefined();
  expect(servidor.subidas).toHaveLength(0);
  expect((screen.getByRole("button", {name: "Enviar"}) as HTMLButtonElement).disabled).toBe(true);
  fireEvent.click(screen.getByRole("button", {name: "Instalar"}));
  await screen.findByText(/Instalando el complemento de lectura de PDF… 25 %/);
  servidor.complemento = {state: "downloading", progress: 95};
  await vi.waitFor(() => expect(servidor.subidas.map(x => x.kind)).toEqual(["pdf"]), {timeout: 4000});
  await screen.findByText(/· Listo/);
}, 10000);

it("un PDF escaneado en un sistema sin soporte explica que no se puede leer", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce("pdfSinTexto");
  chatClaude({complemento: {state: "unsupported"}});
  await screen.findByRole("textbox", {name: "Mensaje"});
  await adjuntar();
  expect(await screen.findByText(/no se puede instalar el complemento de lectura de PDF, así que Claude no puede leerlo/)).toBeDefined();
  expect(screen.queryByRole("button", {name: "Instalar"})).toBeNull();
});

it("un PDF de pocas páginas pero de más de 20 MB se lee por partes, no entero", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 7});
  chatClaude({complemento: {state: "ready"}});
  const grande = pdf();
  Object.defineProperty(grande, "size", {value: 25 << 20});
  await adjuntar(grande);
  expect(await screen.findByText("7 páginas · Claude lo lee por partes, hasta 20 páginas por vez · Listo")).toBeDefined();
});

it("sin el complemento, un PDF de más de 100 páginas dice que Claude recibe solo el texto", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 150, texto: "hola"});
  chatClaude({complemento: {state: "failed"}});
  await adjuntar();
  expect(await screen.findByText(/^150 páginas · Claude recibe solo el texto/)).toBeDefined();
});

it("si el complemento desapareció después de abrir el chat, al adjuntar un PDF lo nota y ofrece instalarlo", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValue({paginas: 3, texto: "texto"});
  const {servidor} = chatClaude({complemento: {state: "ready"}});
  await screen.findByRole("textbox", {name: "Mensaje"});
  await new Promise(r => setTimeout(r, 30));
  servidor.complemento = {state: "missing"};
  await adjuntar();
  expect(await screen.findByText(/hace falta instalar el complemento de lectura de PDF/)).toBeDefined();
  expect(screen.getByRole("button", {name: "Instalar"})).toBeDefined();
});

it("lee el PDF aunque el selector de archivos vacíe su lista enseguida", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValue({paginas: 3});
  chatClaude({complemento: {state: "ready"}});
  await screen.findByRole("textbox", {name: "Mensaje"});
  await new Promise(r => setTimeout(r, 30));
  const entrada = screen.getByLabelText("Elegir archivos") as HTMLInputElement;
  const lista = [pdf()];
  fireEvent.change(entrada, {target: {files: lista}});
  lista.length = 0;
  expect(await screen.findByText(/3 páginas/)).toBeDefined();
});

it("un chat de Codex con localFiles avisa del complemento con su nombre, ofrece instalar y sube el PDF", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValue({paginas: 3, texto: "texto"});
  const {servidor} = chatClaude({agente: "codex", nombre: "Codex", complemento: {state: "missing"}});
  await adjuntar();
  expect(await screen.findByText(/Codex va a leer solo el texto de este PDF.*complemento de lectura de PDF/)).toBeDefined();
  expect(screen.queryByText(/Claude/)).toBeNull();
  expect(screen.getByRole("button", {name: "Instalar"})).toBeDefined();
  await vi.waitFor(() => expect(servidor.subidas.map(x => x.kind)).toEqual(["text", "pdf"]));
  fireEvent.click(screen.getByRole("button", {name: "Instalar"}));
  expect(await screen.findByText(/cuando termine, Codex va a poder ver/)).toBeDefined();
});

it("un chat de Codex con localFiles dice cómo lo lee Codex", async () => {
  vi.mocked(leerPdfClaude).mockResolvedValueOnce({paginas: 7});
  chatClaude({agente: "codex", nombre: "Codex"});
  await adjuntar();
  expect(await screen.findByText(/^7 páginas · Codex lo lee entero/)).toBeDefined();
});

it("un chat sin localFiles no muestra el aviso del complemento ni sube el PDF", async () => {
  const {servidor, fetcher} = chatClaude({agente: "codex", nombre: "Codex", localFiles: false, complemento: {state: "missing"}});
  await adjuntar();
  await new Promise(r => setTimeout(r, 50));
  expect(screen.queryByRole("button", {name: "Instalar"})).toBeNull();
  expect(screen.queryByText(/complemento de lectura/)).toBeNull();
  expect(servidor.subidas).toHaveLength(0);
  expect(fetcher.mock.calls.some(([route]) => route.includes("/pdf-support"))).toBe(false);
});
