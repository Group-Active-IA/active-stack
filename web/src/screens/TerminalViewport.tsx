import { useEffect, useRef } from "react";
import type { Terminal } from "@xterm/xterm";
import type { FitAddon } from "@xterm/addon-fit";
import { terminalAPI, type SesionTerminal } from "./terminalApi";
import estilos from "./SesionesTerminal.module.css";
import "@xterm/xterm/css/xterm.css";

export function TerminalViewport({
  sesion, etiqueta, alParar, alError,
}: {sesion: SesionTerminal; etiqueta: string; alParar: () => void; alError: () => void}) {
  const nodo = useRef<HTMLDivElement>(null);
  const alPararRef = useRef(alParar);
  const alErrorRef = useRef(alError);
  alPararRef.current = alParar;
  alErrorRef.current = alError;

  useEffect(() => {
    const control = new AbortController();
    const {signal} = control;
    let terminal: Terminal | undefined;
    let adaptador: FitAddon | undefined;
    let observado: ResizeObserver | undefined;
    let espera: number | undefined;
    let offset = 0;
    let cola = Promise.resolve();
    let activo = true;

    function error() {
      if (!signal.aborted) alErrorRef.current();
    }
    async function leer() {
      try {
        const salida = await terminalAPI.salida(sesion.id, offset, signal);
        if (signal.aborted) return;
        offset = salida.offset;
        if (salida.dropped) terminal?.clear();
        if (salida.data) {
          terminal?.write(Uint8Array.from(atob(salida.data), c => c.charCodeAt(0)));
        }
        if (salida.running) espera = window.setTimeout(leer, 120);
        else {
          activo = false;
          alPararRef.current();
        }
      } catch { error(); }
    }

    void (async () => {
      try {
        const [{Terminal}, {FitAddon}] = await Promise.all([import("@xterm/xterm"), import("@xterm/addon-fit")]);
        if (signal.aborted || !nodo.current) return;
        terminal = new Terminal({
          disableStdin: false,
          fontFamily: "var(--as-font-mono)",
          scrollback: 1200,
          cursorBlink: false,
        });
        adaptador = new FitAddon();
        terminal.loadAddon(adaptador);
        terminal.open(nodo.current);
        observado = new ResizeObserver(() => adaptador?.fit());
        observado.observe(nodo.current);
        terminal.onResize(({cols, rows}) => {
          if (activo) void terminalAPI.ajustar(sesion.id, Math.min(400, cols), Math.min(200, rows), signal)
            .catch(() => { /* The process may have stopped before the fit completed. */ });
        });
        terminal.onData(data => {
          if (!activo) return;
          const bytes = new TextEncoder().encode(data);
          cola = cola.then(async () => {
            for (let i = 0; i < bytes.length && !signal.aborted && activo; i += 4096) {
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
      window.clearTimeout(espera);
      observado?.disconnect();
      terminal?.dispose();
    };
  }, [sesion.id]);

  return <div ref={nodo} className={estilos.terminal} aria-label={etiqueta} />;
}
