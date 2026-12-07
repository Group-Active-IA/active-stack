import { useEffect, useRef, type Ref } from "react";
import type { Terminal } from "@xterm/xterm";
import type { FitAddon } from "@xterm/addon-fit";
import { terminalAPI, type SesionTerminal, type TamanoTerminal } from "./terminalApi";
import estilos from "./SesionesTerminal.module.css";
import "@xterm/xterm/css/xterm.css";

const fuenteTerminal = '"JetBrains Mono", Consolas, monospace';

async function cargarTerminal() {
  const [{Terminal}, {FitAddon}] = await Promise.all([
    import("@xterm/xterm"),
    import("@xterm/addon-fit"),
    // Measure with the packaged face, falling back to Consolas or monospace.
    document.fonts?.load(`1em ${fuenteTerminal}`).catch(() => {}),
  ]);
  return {Terminal, FitAddon};
}

function tamanoCompatible(cols: number, rows: number): TamanoTerminal {
  return {columns: Math.max(2, Math.min(400, cols)), rows: Math.max(2, Math.min(200, rows))};
}

export function TerminalMedicion({nodo}: {nodo: Ref<HTMLDivElement>}) {
  return <div className={estilos.medicion} aria-hidden="true" inert>
    <div className={estilos.columnas}>
      <div className={estilos.panel}><div ref={nodo} className={estilos.terminal} /></div>
    </div>
  </div>;
}

// Salida ya recibida de cada sesión. Al volver a una pestaña la terminal se vuelve a crear:
// con esta copia se repinta de una vez y se sigue desde el offset, sin pedir todo de nuevo.
const TOPE_SALIDA_GUARDADA = 1 << 20;
const salidaGuardada = new Map<string, {partes: Uint8Array[]; bytes: number; offset: number}>();
export function vaciarSalidaGuardada() { salidaGuardada.clear(); }
// Tras borrar el historial de un proyecto, lo que quedó guardado ya no existe en el servidor.
export function vaciarSalidaGuardadaDe(projectId: string) {
  for (const clave of [...salidaGuardada.keys()]) if (clave.startsWith(`${projectId}:`)) salidaGuardada.delete(clave);
}

export async function medirTerminal(nodo: HTMLDivElement | null): Promise<TamanoTerminal> {
  const {Terminal, FitAddon} = await cargarTerminal();
  if (!nodo?.isConnected) throw Error("Terminal viewport unavailable");
  const terminal = new Terminal({fontFamily: fuenteTerminal, disableStdin: true});
  try {
    const adaptador = new FitAddon();
    terminal.loadAddon(adaptador);
    terminal.open(nodo);
    const medidas = adaptador.proposeDimensions();
    if (!medidas || !Number.isFinite(medidas.cols) || !Number.isFinite(medidas.rows)) {
      throw Error("Terminal dimensions unavailable");
    }
    return tamanoCompatible(medidas.cols, medidas.rows);
  } finally {
    terminal.dispose();
  }
}

export function TerminalViewport({
  sesion, etiqueta, visible = true, reintento, alParar, alError, alConectar, alPerderSalida,
}: {sesion: SesionTerminal; etiqueta: string; visible?: boolean; reintento: number; alParar: () => void; alError: () => void; alConectar: () => void; alPerderSalida: () => void}) {
  const nodo = useRef<HTMLDivElement>(null);
  const alPararRef = useRef(alParar);
  const alErrorRef = useRef(alError);
  const alConectarRef = useRef(alConectar);
  const alPerderRef = useRef(alPerderSalida);
  const recuperar = useRef<() => void>(() => {});
  const actualizarVisibilidad = useRef<() => void>(() => {});
  const visibleRef = useRef(visible);
  alPararRef.current = alParar;
  alErrorRef.current = alError;
  alConectarRef.current = alConectar;
  alPerderRef.current = alPerderSalida;
  visibleRef.current = visible;
  useEffect(() => { if (reintento) recuperar.current(); }, [reintento]);
  useEffect(() => actualizarVisibilidad.current(), [visible]);

  useEffect(() => {
    const control = new AbortController();
    const {signal} = control;
    let terminal: Terminal | undefined;
    let adaptador: FitAddon | undefined;
    let observado: ResizeObserver | undefined;
    let cambioTema: MutationObserver | undefined;
    let espera: number | undefined;
    let pausaAjuste: number | undefined;
    const claveSalida = `${sesion.projectId}:${sesion.id}`;
    let offset = 0;
    let cola = Promise.resolve();
    let activo = sesion.running;
    let conectado = true;
    let lectura: AbortController | undefined;
    let salidaFinalizada = false;

    function error() {
      if (!signal.aborted) {
        conectado = false;
        window.clearTimeout(espera);
        alErrorRef.current();
      }
    }
    async function leer() {
      if (!terminal || lectura || salidaFinalizada || !visibleRef.current || signal.aborted) return;
      const consulta = new AbortController();
      lectura = consulta;
      window.clearTimeout(espera);
      try {
        const salida = await terminalAPI.salida(sesion.projectId, sesion.id, offset, consulta.signal);
        if (consulta.signal.aborted) return;
        offset = salida.offset;
        if (!conectado) {
          conectado = true;
          alConectarRef.current();
        }
        if (salida.dropped) {
          terminal.clear();
          salidaGuardada.delete(claveSalida);
          alPerderRef.current();
        }
        if (salida.data) {
          const bytes = Uint8Array.from(atob(salida.data), c => c.charCodeAt(0));
          terminal?.write(bytes);
          const guardada = salidaGuardada.get(claveSalida) ?? {partes: [], bytes: 0, offset: 0};
          guardada.partes.push(bytes);
          guardada.bytes += bytes.length;
          guardada.offset = salida.offset;
          if (guardada.bytes > TOPE_SALIDA_GUARDADA) salidaGuardada.delete(claveSalida);
          else salidaGuardada.set(claveSalida, guardada);
        }
        if (salida.running) espera = window.setTimeout(leer, 120);
        else {
          activo = false;
          salidaFinalizada = true;
          alPararRef.current();
        }
      } catch {
        if (!consulta.signal.aborted) error();
      } finally {
        if (lectura === consulta) lectura = undefined;
      }
    }
    recuperar.current = () => { void leer(); };
    function pausar() {
      window.clearTimeout(espera);
      lectura?.abort();
      lectura = undefined;
    }
    actualizarVisibilidad.current = () => {
      if (!visibleRef.current) { pausar(); return; }
      adjust();
      if (conectado) void leer();
    };
    function adjust() {
      if (visibleRef.current && terminal && adaptador) {
        const medidas = adaptador.proposeDimensions();
        if (medidas && Number.isFinite(medidas.cols) && Number.isFinite(medidas.rows)) {
          const {columns, rows} = tamanoCompatible(medidas.cols, medidas.rows);
          if (columns !== terminal.cols || rows !== terminal.rows) terminal.resize(columns, rows);
        }
      }
    }

    void (async () => {
      try {
        const {Terminal, FitAddon} = await cargarTerminal();
        if (signal.aborted || !nodo.current) return;
        const temaActual = () => {
          const tokens = getComputedStyle(document.documentElement);
          const color = (nombre: string) => tokens.getPropertyValue(`--as-color-${nombre}`).trim();
          return {
            background: color("surface-subtle"),
            foreground: color("text"),
            cursor: color("accent"),
            cursorAccent: color("on-accent"),
            selectionBackground: color("accent-line"),
            selectionForeground: color("text"),
            selectionInactiveBackground: color("surface-sunken"),
          };
        };
        terminal = new Terminal({
          disableStdin: !activo,
          fontFamily: fuenteTerminal,
          theme: temaActual(),
          minimumContrastRatio: 4.5,
          scrollback: 1200,
          cursorBlink: false,
        });
        // Los colores se leen de los tokens: si se cambia el tema con la terminal abierta, se repintan.
        const abierta = terminal;
        cambioTema = new MutationObserver(() => { abierta.options.theme = temaActual(); });
        cambioTema.observe(document.documentElement, {attributes: true, attributeFilter: ["data-tema"]});
        adaptador = new FitAddon();
        terminal.loadAddon(adaptador);
        terminal.open(nodo.current);
        // Un ajuste por pausa del arrastre, no por cada pixel: reajustar el PTY en cada
        // cuadro duplica la salida en Windows (ConPTY) y repinta de más.
        observado = new ResizeObserver(() => {
          window.clearTimeout(pausaAjuste);
          pausaAjuste = window.setTimeout(adjust, 100);
        });
        observado.observe(nodo.current);
        terminal.onResize(({cols, rows}) => {
          if (activo && conectado && visibleRef.current) void terminalAPI.ajustar(sesion.id, cols, rows, signal)
            .catch(() => { /* The process may have stopped before the fit completed. */ });
        });
        terminal.onData(data => {
          if (!activo || !conectado || !visibleRef.current) return;
          const bytes = new TextEncoder().encode(data);
          cola = cola.then(async () => {
            for (let i = 0; i < bytes.length && !signal.aborted && activo && conectado; i += 4096) {
              const bloque = bytes.subarray(i, i + 4096);
              await terminalAPI.escribir(sesion.id, btoa(String.fromCharCode(...bloque)), signal);
            }
          }).catch(error);
        });
        const previa = salidaGuardada.get(claveSalida);
        if (previa) {
          const todo = new Uint8Array(previa.bytes);
          let posicion = 0;
          for (const parte of previa.partes) { todo.set(parte, posicion); posicion += parte.length; }
          terminal.write(todo);
          offset = previa.offset;
        }
        adjust();
        void leer();
      } catch { error(); }
    })();
    return () => {
      control.abort();
      recuperar.current = () => {};
      actualizarVisibilidad.current = () => {};
      pausar();
      window.clearTimeout(pausaAjuste);
      observado?.disconnect();
      cambioTema?.disconnect();
      terminal?.dispose();
    };
  }, [sesion.id, sesion.projectId]);

  return <div ref={nodo} className={estilos.terminal} aria-label={etiqueta} />;
}
