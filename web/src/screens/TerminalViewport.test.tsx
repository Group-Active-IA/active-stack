import { cleanup, render, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { TerminalViewport, vaciarSalidaGuardada, vaciarSalidaGuardadaDe } from "./TerminalViewport";
import { terminalAPI } from "./terminalApi";

const { terminalOptions, escribir } = vi.hoisted(() => ({ terminalOptions: vi.fn(), escribir: vi.fn() }));

vi.mock("@xterm/xterm", () => ({
  Terminal: class {
    constructor(options: unknown) { terminalOptions(options); }
    loadAddon() {}
    open() {}
    onResize() {}
    onData() {}
    write(data: Uint8Array) { escribir(data); }
    dispose() {}
  },
}));
vi.mock("@xterm/addon-fit", () => ({ FitAddon: class { proposeDimensions() {} } }));
vi.mock("./terminalApi", () => ({
  terminalAPI: { salida: vi.fn(async () => ({offset: 0, running: false})) },
}));

afterEach(() => {
  cleanup();
  vaciarSalidaGuardada();
  vi.clearAllMocks();
  vi.unstubAllGlobals();
  document.documentElement.style.removeProperty("--as-color-surface-subtle");
  document.documentElement.style.removeProperty("--as-color-text");
});

it("pauses the background session and resumes its output at the previous offset", async () => {
  vi.stubGlobal("ResizeObserver", class { observe() {} disconnect() {} });
  const salida = vi.mocked(terminalAPI.salida);
  salida.mockResolvedValueOnce({data: btoa("Test output"), offset: 11, running: true, dropped: false})
    .mockResolvedValueOnce({data: "", offset: 11, running: false, dropped: false});
  const vista = (visible: boolean) => <TerminalViewport sesion={{
    id: "terminal", projectId: "project", directory: "/fixture", agent: "codex",
    agentName: "Codex", mode: "ODD", running: true,
  }} etiqueta="Terminal" visible={visible} reintento={0} alParar={vi.fn()}
    alError={vi.fn()} alConectar={vi.fn()} alPerderSalida={vi.fn()}/>;
  const componente = render(vista(true));
  await waitFor(() => expect(escribir).toHaveBeenCalledTimes(1));
  componente.rerender(vista(false));
  await new Promise(resolve => setTimeout(resolve, 150));
  expect(salida).toHaveBeenCalledTimes(1);
  componente.rerender(vista(true));
  await waitFor(() => expect(salida.mock.calls.map(call => call[2])).toEqual([0, 11]));
  expect(escribir).toHaveBeenCalledTimes(1);
  expect(terminalOptions).toHaveBeenCalledTimes(1);
});

it("measures terminal cells after loading the packaged font and uses the design tokens", async () => {
  document.documentElement.style.setProperty("--as-color-surface-subtle", "#fafbfc");
  document.documentElement.style.setProperty("--as-color-text", "#16181d");
  vi.stubGlobal("ResizeObserver", class { observe() {} disconnect() {} });
  let terminarCarga!: (faces: FontFace[]) => void;
  const promise = new Promise<FontFace[]>(resolve => { terminarCarga = resolve; });
  const load = vi.fn(() => promise);
  const previousFonts = Object.getOwnPropertyDescriptor(document, "fonts");
  Object.defineProperty(document, "fonts", { configurable: true, value: { load } });

  try {
    render(<TerminalViewport sesion={{
      id: "terminal", projectId: "project", directory: "/fixture", agent: "codex",
      agentName: "Codex", mode: "ODD", running: false,
    }} etiqueta="Terminal" reintento={0} alParar={vi.fn()} alError={vi.fn()}
      alConectar={vi.fn()} alPerderSalida={vi.fn()} />);
    await waitFor(() => expect(load).toHaveBeenCalledWith(expect.stringContaining('"JetBrains Mono"')));
    expect(terminalOptions).not.toHaveBeenCalled();
    terminarCarga([]);
    await waitFor(() => expect(terminalOptions).toHaveBeenCalledWith(expect.objectContaining({
      fontFamily: '"JetBrains Mono", Consolas, monospace',
      theme: expect.objectContaining({ background: "#fafbfc", foreground: "#16181d" }),
      minimumContrastRatio: 4.5,
    })));
  } finally {
    if (previousFonts) Object.defineProperty(document, "fonts", previousFonts);
    else Reflect.deleteProperty(document, "fonts");
  }
});

it("repinta lo ya recibido de una vez al volver a la sesión y sigue desde su offset", async () => {
  vi.stubGlobal("ResizeObserver", class { observe() {} disconnect() {} });
  const salida = vi.mocked(terminalAPI.salida);
  salida.mockResolvedValueOnce({data: btoa("Hola"), offset: 4, running: true, dropped: false})
    .mockResolvedValue({data: "", offset: 4, running: true, dropped: false});
  const sesion = {id: "terminal", projectId: "project", directory: "/fixture", agent: "codex", agentName: "Codex", mode: "ODD" as const, running: true};
  const vista = () => <TerminalViewport sesion={sesion} etiqueta="Terminal" reintento={0} alParar={vi.fn()}
    alError={vi.fn()} alConectar={vi.fn()} alPerderSalida={vi.fn()}/>;
  const primera = render(vista());
  await waitFor(() => expect(escribir).toHaveBeenCalledTimes(1));
  primera.unmount();
  salida.mockClear();
  escribir.mockClear();
  render(vista());
  await waitFor(() => expect(salida).toHaveBeenCalled());
  expect(salida.mock.calls[0]?.[2]).toBe(4);
  expect(escribir).toHaveBeenCalledTimes(1);
  expect(new TextDecoder().decode(escribir.mock.calls[0]?.[0])).toBe("Hola");
});

it("no repinta un historial borrado: vaciar la copia de un proyecto vuelve a pedir desde el principio", async () => {
  vi.stubGlobal("ResizeObserver", class { observe() {} disconnect() {} });
  const salida = vi.mocked(terminalAPI.salida);
  salida.mockResolvedValueOnce({data: btoa("Hola"), offset: 4, running: false, dropped: false})
    .mockResolvedValue({data: "", offset: 0, running: false, dropped: false});
  const sesion = {id: "archivada", projectId: "project", directory: "/fixture", agent: "codex", agentName: "Codex", mode: "ODD" as const, running: false};
  const vista = () => <TerminalViewport sesion={sesion} etiqueta="Terminal" reintento={0} alParar={vi.fn()}
    alError={vi.fn()} alConectar={vi.fn()} alPerderSalida={vi.fn()}/>;
  const primera = render(vista());
  await waitFor(() => expect(escribir).toHaveBeenCalledTimes(1));
  primera.unmount();
  vaciarSalidaGuardadaDe("otro");
  vaciarSalidaGuardadaDe("project");
  salida.mockClear();
  escribir.mockClear();
  render(vista());
  await waitFor(() => expect(salida).toHaveBeenCalled());
  expect(salida.mock.calls[0]?.[2]).toBe(0);
  expect(escribir).not.toHaveBeenCalled();
});
