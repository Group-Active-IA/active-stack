// Lógica pura del layout de bloques: sin React ni librería, para poder probarla sin DOM.
export const COLUMNAS = 12;

export interface Celda {
  i: string;
  x: number;
  y: number;
  w: number;
  h: number;
  minW?: number;
  minH?: number;
}

export interface EstadoGrilla {
  layout: Celda[];
  ocultos: string[];
}

const acotar = (valor: number, min: number, max: number) => Math.max(min, Math.min(max, valor));

export function mover(layout: Celda[], id: string, dx: number, dy: number): Celda[] {
  return layout.map(c => c.i !== id ? c : {
    ...c, x: acotar(c.x + dx, 0, COLUMNAS - c.w), y: Math.max(0, c.y + dy),
  });
}

export function redimensionar(layout: Celda[], id: string, dw: number, dh: number): Celda[] {
  return layout.map(c => c.i !== id ? c : {
    ...c,
    w: acotar(c.w + dw, c.minW ?? 1, COLUMNAS - c.x),
    h: Math.max(c.minH ?? 1, c.h + dh),
  });
}

// Reemplaza solo las celdas que la librería informó (las visibles): las de los
// bloques ocultos conservan su posición para cuando se vuelvan a mostrar.
export function fusionar(actual: Celda[], informadas: readonly Celda[]): Celda[] {
  const porId = new Map(informadas.map(c => [c.i, c]));
  return actual.map(c => {
    const nueva = porId.get(c.i);
    return nueva ? { ...c, x: nueva.x, y: nueva.y, w: nueva.w, h: nueva.h } : c;
  });
}

function esCelda(valor: unknown): valor is Celda {
  if (!valor || typeof valor !== "object") return false;
  const c = valor as Record<string, unknown>;
  return typeof c.i === "string"
    && [c.x, c.y, c.w, c.h].every(n => typeof n === "number" && Number.isInteger(n) && n >= 0)
    && (c.w as number) >= 1 && (c.h as number) >= 1 && (c.x as number) + (c.w as number) <= COLUMNAS;
}

// Lo guardado se descarta si ya no coincide con los bloques actuales: mejor el
// diseño por defecto que un layout con bloques que no existen.
export function leerEstado(crudo: string | null, ids: string[], porDefecto: EstadoGrilla): EstadoGrilla {
  if (!crudo) return porDefecto;
  try {
    const dato = JSON.parse(crudo) as { layout?: unknown; ocultos?: unknown };
    if (!Array.isArray(dato.layout) || !dato.layout.every(esCelda)) return porDefecto;
    const guardados = new Set(dato.layout.map(c => c.i));
    if (guardados.size !== ids.length || !ids.every(id => guardados.has(id))) return porDefecto;
    const ocultos = Array.isArray(dato.ocultos) ? dato.ocultos.filter((id): id is string => typeof id === "string" && ids.includes(id)) : [];
    const minimos = new Map(porDefecto.layout.map(c => [c.i, c]));
    return {
      layout: dato.layout.map(c => ({ ...c, minW: minimos.get(c.i)?.minW, minH: minimos.get(c.i)?.minH })),
      ocultos,
    };
  } catch {
    return porDefecto;
  }
}
