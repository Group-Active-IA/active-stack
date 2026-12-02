import { useEffect, useRef } from "react";
import type { Terminal } from "@xterm/xterm";
import type { FitAddon } from "@xterm/addon-fit";
import { terminalAPI, type SesionTerminal } from "./terminalApi";
import estilos from "./SesionesTerminal.module.css";
import "@xterm/xterm/css/xterm.css";

const fuenteTerminal = '"JetBrains Mono", Consolas, monospace';

export function TerminalViewport({
  sesion, etiqueta, reintento, alParar, alError, alConectar, alPerderSalida,
}: {sesion: SesionTerminal; etiqueta: string; reintento: number; alParar: () => void; alError: () => void; alConectar: () => void; alPerderSalida: () => void}) {
  const nodo = useRef<HTMLDivElement>(null);
  const alPararRef = useRef(alParar);
  const alErrorRef = useRef(alError);
  const alConectarRef = useRef(alConectar);
  const alPerderRef = useRef(alPerderSalida);
  const recuperar = useRef<() => void>(() => {});
  alPararRef.current = alParar;
  alErrorRef.current = alError;
  alConectarRef.current = alConectar;
  alPerderRef.current = alPerderSalida;
  useEffect(() => { if (reintento) recuperar.current(); }, [reintento]);

  useEffect(() => {
    const control = new AbortController();
    const {signal} = control;
    let terminal: Terminal | undefined;
    let adaptador: FitAddon | undefined;
    let observado: ResizeObserver | undefined;
    let espera: number | undefined;
    let offset = 0;
    let cola = Promise.resolve();
    let activo = sesion.running;
    let conectado = true;
    let leyendo = false;

    function error() {
      if (!signal.aborted) {
        conectado = false;
        window.clearTimeout(espera);
        alErrorRef.current();
      }
    }
    async function leer() {
      if (!terminal || leyendo || signal.aborted) return;
      leyendo = true;
      window.clearTimeout(espera);
      try {
        const salida = await terminalAPI.salida(sesion.projectId, sesion.id, offset, signal);
        if (signal.aborted) return;
        offset = salida.offset;
        if (!conectado) {
          conectado = true;
          alConectarRef.current();
        }
        if (salida.dropped) {
          terminal.clear();
          alPerderRef.current();
        }
        if (salida.data) {
          terminal?.write(Uint8Array.from(atob(salida.data), c => c.charCodeAt(0)));
        }
        if (salida.running) espera = window.setTimeout(leer, 120);
        else {
          activo = false;
          alPararRef.current();
        }
      } catch { error(); } finally { leyendo = false; }
    }
    recuperar.current = () => { void leer(); };

    void (async () => {
      try {
        const [{Terminal}, {FitAddon}] = await Promise.all([
          import("@xterm/xterm"),
          import("@xterm/addon-fit"),
          // Measure with the packaged face. If loading fails, xterm measures Consolas or monospace.
          document.fonts?.load(`1em ${fuenteTerminal}`).catch(() => {}),
        ]);
        if (signal.aborted || !nodo.current) return;
        const tokens = getComputedStyle(document.documentElement);
        const color = (nombre: string) => tokens.getPropertyValue(`--as-color-${nombre}`).trim();
        terminal = new Terminal({
          disableStdin: false,
          fontFamily: fuenteTerminal,
          theme: {
            background: color("surface-subtle"),
            foreground: color("text"),
            cursor: color("accent"),
            cursorAccent: color("on-accent"),
            selectionBackground: color("accent-line"),
            selectionForeground: color("text"),
            selectionInactiveBackground: color("surface-sunken"),
          },
          minimumContrastRatio: 4.5,
          scrollback: 1200,
          cursorBlink: false,
        });
        adaptador = new FitAddon();
        terminal.loadAddon(adaptador);
        terminal.open(nodo.current);
        observado = new ResizeObserver(() => adaptador?.fit());
        observado.observe(nodo.current);
        terminal.onResize(({cols, rows}) => {
          if (activo && conectado) void terminalAPI.ajustar(sesion.id, Math.min(400, cols), Math.min(200, rows), signal)
            .catch(() => { /* The process may have stopped before the fit completed. */ });
        });
        terminal.onData(data => {
          if (!activo || !conectado) return;
          const bytes = new TextEncoder().encode(data);
          cola = cola.then(async () => {
            for (let i = 0; i < bytes.length && !signal.aborted && activo && conectado; i += 4096) {
              const bloque = bytes.subarray(i, i + 4096);
              await terminalAPI.escribir(sesion.id, btoa(String.fromCharCode(...bloque)), signal);
            }
          }).catch(error);
        });
        adaptador.fit();
        void leer();
      } catch { error(); }
    })();
    return () => {
      control.abort();
      recuperar.current = () => {};
      window.clearTimeout(espera);
      observado?.disconnect();
      terminal?.dispose();
    };
  }, [sesion.id, sesion.projectId]);

  return <div ref={nodo} className={estilos.terminal} aria-label={etiqueta} />;
}
