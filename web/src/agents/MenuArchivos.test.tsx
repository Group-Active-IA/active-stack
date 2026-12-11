import { act, cleanup, render, renderHook, screen, fireEvent } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { insertarArchivo, MenuArchivos, mencionArchivo, tokenArchivo, useArchivos } from "./MenuArchivos";
import { ProveedorIdioma } from "../i18n/idioma";
import * as api from "./archivosApi";

describe("tokenArchivo", () => {
  it("finds the @token at the cursor, at the start or in the middle", () => {
    expect(tokenArchivo("@src", 4)).toEqual({inicio: 0, fin: 4, consulta: "src"});
    expect(tokenArchivo("mirá @src/ap ahora", 12)).toEqual({inicio: 5, fin: 12, consulta: "src/ap"});
    expect(tokenArchivo("mirá @src/ap ahora", 10)).toEqual({inicio: 5, fin: 12, consulta: "src/"});
    expect(tokenArchivo("mirá @", 6)).toEqual({inicio: 5, fin: 6, consulta: ""});
  });
  it("ignores an @ inside a word, a cursor before it, or no @ at all", () => {
    expect(tokenArchivo("ana@correo.com", 14)).toBeUndefined();
    expect(tokenArchivo("mirá @src", 5)).toBeUndefined();
    expect(tokenArchivo("mirá @src y más", 14)).toBeUndefined();
    expect(tokenArchivo("sin mención", 5)).toBeUndefined();
    expect(tokenArchivo("", 0)).toBeUndefined();
  });
  it("accepts spaces inside @\"quotes\" until the closing quote", () => {
    expect(tokenArchivo('ver @"mi arch', 13)).toEqual({inicio: 4, fin: 13, consulta: "mi arch"});
    expect(tokenArchivo('ver @"mi arch" y más', 13)).toEqual({inicio: 4, fin: 14, consulta: "mi arch"});
    expect(tokenArchivo('ver @"mi archivo.md" y más', 24)).toBeUndefined();
  });
});

describe("insertarArchivo", () => {
  it("replaces the token with @path and a trailing space", () => {
    expect(insertarArchivo("mirá @re", 8, "README.md")).toEqual({texto: "mirá @README.md ", cursor: 16});
    expect(insertarArchivo("@src", 4, "src/app.go")).toEqual({texto: "@src/app.go ", cursor: 12});
  });
  it("keeps what follows and does not double the space", () => {
    expect(insertarArchivo("mirá @re ahora", 8, "README.md")).toEqual({texto: "mirá @README.md ahora", cursor: 16});
    expect(insertarArchivo("mirá @re_ahora", 8, "README.md")).toEqual({texto: "mirá @README.md ", cursor: 16});
  });
  it("a folder leaves @folder/ open, with no space, the cursor at the end and the rest untouched", () => {
    expect(insertarArchivo("mirá @sr", 8, "src", true)).toEqual({texto: "mirá @src/", cursor: 10});
    expect(insertarArchivo("@src/ag y más", 7, "src/agents", true)).toEqual({texto: "@src/agents/ y más", cursor: 12});
    expect(insertarArchivo("ver @mi", 7, "mi carpeta", true)).toEqual({texto: 'ver @"mi carpeta/"', cursor: 17});
    expect(tokenArchivo('ver @"mi carpeta/"', 17)?.consulta).toBe("mi carpeta/");
  });
  it("quotes paths with spaces", () => {
    expect(mencionArchivo("mi archivo.md")).toBe('@"mi archivo.md"');
    expect(insertarArchivo("ver @mi", 7, "mi archivo.md")).toEqual({texto: 'ver @"mi archivo.md" ', cursor: 21});
    expect(insertarArchivo('ver @"mi ar" ya', 11, "mi archivo.md")).toEqual({texto: 'ver @"mi archivo.md" ya', cursor: 21});
  });
});

describe("useArchivos", () => {
  beforeEach(() => { vi.useFakeTimers(); });
  afterEach(() => { vi.useRealTimers(); vi.restoreAllMocks(); });

  it("debounces, cancels the stale request and drops old results", async () => {
    const señales: AbortSignal[] = [];
    const espia = vi.spyOn(api, "listarArchivos").mockImplementation(async (_p, _i, consulta, signal) => {
      if (signal) señales.push(signal);
      return {files: [{path: `${consulta}.md`}]};
    });
    const {result, rerender} = renderHook(({texto}) => useArchivos("p", "c", texto, texto.length), {initialProps: {texto: "@a"}});
    rerender({texto: "@ab"});
    rerender({texto: "@abc"});
    expect(espia).not.toHaveBeenCalled();
    expect(result.current).toEqual([]);
    await act(async () => { await vi.advanceTimersByTimeAsync(200); });
    expect(espia).toHaveBeenCalledTimes(1);
    expect(espia.mock.calls[0]![2]).toBe("abc");
    expect(result.current).toEqual([{path: "abc.md"}]);
    rerender({texto: "@abcd"});
    expect(result.current).toEqual([]);
    await act(async () => { await vi.advanceTimersByTimeAsync(200); });
    expect(result.current).toEqual([{path: "abcd.md"}]);
    rerender({texto: "sin mención"});
    expect(result.current).toEqual([]);
    expect(señales.at(-1)!.aborted).toBe(true);
  });

  it("aborts an in-flight request when the text changes", async () => {
    let señal: AbortSignal | undefined;
    vi.spyOn(api, "listarArchivos").mockImplementation((_p, _i, _c, signal) => { señal = signal; return new Promise(() => {}); });
    const {rerender} = renderHook(({texto}) => useArchivos("p", "c", texto, texto.length), {initialProps: {texto: "@a"}});
    await act(async () => { await vi.advanceTimersByTimeAsync(200); });
    expect(señal?.aborted).toBe(false);
    rerender({texto: "@ab"});
    expect(señal?.aborted).toBe(true);
  });

  it("stays empty when closed or when the request fails", async () => {
    const espia = vi.spyOn(api, "listarArchivos").mockRejectedValue(new Error("x"));
    const {result, rerender} = renderHook(({cerrado}) => useArchivos("p", "c", "@a", 2, cerrado), {initialProps: {cerrado: true}});
    await act(async () => { await vi.advanceTimersByTimeAsync(200); });
    expect(espia).not.toHaveBeenCalled();
    rerender({cerrado: false});
    await act(async () => { await vi.advanceTimersByTimeAsync(200); });
    expect(espia).toHaveBeenCalledTimes(1);
    expect(result.current).toEqual([]);
  });
});

describe("MenuArchivos", () => {
  it("renders a listbox with the active option and picks on mouse down", () => {
    const elegir = vi.fn();
    render(<ProveedorIdioma inicial="es"><MenuArchivos id="m" lista={[{path: "README.md"}, {path: "src/app.go"}]} activo={1} alElegir={elegir} /></ProveedorIdioma>);
    const opciones = screen.getAllByRole("option");
    expect(screen.getByRole("listbox")).toBeTruthy();
    expect(opciones[1]!.getAttribute("aria-selected")).toBe("true");
    expect(opciones[0]!.getAttribute("aria-selected")).toBe("false");
    expect(opciones[1]!.textContent).toContain("app.go");
    expect(opciones[1]!.textContent).toContain("src");
    fireEvent.mouseDown(opciones[1]!);
    expect(elegir).toHaveBeenCalledWith({path: "src/app.go"});
  });
  it("shows folders with an icon and a trailing slash", () => {
    cleanup();
    render(<ProveedorIdioma inicial="es"><MenuArchivos id="m" lista={[{path: "src", dir: true}, {path: "README.md"}]} activo={0} alElegir={() => {}} /></ProveedorIdioma>);
    const [carpeta, archivo] = screen.getAllByRole("option");
    expect(carpeta!.textContent).toContain("src/");
    expect(carpeta!.querySelector("svg")).not.toBeNull();
    expect(archivo!.querySelector("svg")).toBeNull();
  });
  it("renders nothing for an empty list", () => {
    const {container} = render(<ProveedorIdioma inicial="es"><MenuArchivos id="m" lista={[]} activo={0} alElegir={() => {}} /></ProveedorIdioma>);
    expect(container.firstChild).toBeNull();
  });
});
