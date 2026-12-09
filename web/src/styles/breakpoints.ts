export const BREAKPOINTS = {
  "--as-movil": "(width <= 48rem)",
  "--as-escritorio": "(width > 48rem)",
  "--as-contenido-estrecho": "(width <= 64rem)",
  "--as-escritorio-amplio": "(width >= 80rem)",
  "--as-bajo": "(height <= 48rem)",
} as const;

export function consultaBreakpoint(consulta: string): string | undefined {
  const nombre = /^\((--as-[\w-]+)\)$/.exec(consulta)?.[1];
  return nombre && Object.hasOwn(BREAKPOINTS, nombre)
    ? BREAKPOINTS[nombre as keyof typeof BREAKPOINTS]
    : undefined;
}
