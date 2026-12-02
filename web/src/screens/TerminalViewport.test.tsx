import { cleanup, render, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { TerminalViewport } from "./TerminalViewport";

const { terminalOptions } = vi.hoisted(() => ({ terminalOptions: vi.fn() }));

vi.mock("@xterm/xterm", () => ({
  Terminal: class {
    constructor(options: unknown) { terminalOptions(options); }
    loadAddon() {}
    open() {}
    onResize() {}
    onData() {}
    dispose() {}
  },
}));
vi.mock("@xterm/addon-fit", () => ({ FitAddon: class { fit() {} } }));
vi.mock("./terminalApi", () => ({
  terminalAPI: { salida: vi.fn(async () => ({offset: 0, running: false})) },
}));

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  document.documentElement.style.removeProperty("--as-color-surface-subtle");
  document.documentElement.style.removeProperty("--as-color-text");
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
