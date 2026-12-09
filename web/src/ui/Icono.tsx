import estilos from "./Icono.module.css";

// Trazos compartidos por navegación, acciones y avisos.
const TRAZOS = {
  carpeta: "M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z",
  cuadricula: "M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z",
  casa: "M4 11l8-7 8 7v8a1 1 0 0 1-1 1h-4v-6H9v6H5a1 1 0 0 1-1-1z",
  lista: "M9 6h11M9 12h11M9 18h11M4 6h.01M4 12h.01M4 18h.01",
  chat: "M4 5h16v11H9l-5 4z",
  capas: "M12 3l9 5-9 5-9-5zM3 13l9 5 9-5",
  enchufe: "M9 3v5M15 3v5M6 8h12v3a6 6 0 0 1-12 0zM12 17v4",
  documento: "M6 3h8l4 4v14H6zM14 3v4h4M9 12h6M9 16h6",
  robot: "M5 8h14v11H5zM12 4v4M9 13h.01M15 13h.01",
  actualizar: "M20 11a8 8 0 0 0-14-4L4 9M4 4v5h5M4 13a8 8 0 0 0 14 4l2-2M20 20v-5h-5",
  guardar: "M5 4h11l3 3v13H5zM8 4v5h7V4M8 20v-6h8v6",
  engranaje: "M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6zM12 3v3M12 18v3M3 12h3M18 12h3M5.6 5.6l2.1 2.1M16.3 16.3l2.1 2.1M18.4 5.6l-2.1 2.1M7.7 16.3l-2.1 2.1",
  medidor: "M4 18a8 8 0 1 1 16 0M12 18l4-6",
  cerrar: "M6 6l12 12M18 6 6 18",
  computadora: "M4 5h16v11H4zM12 16v4M8 20h8",
  contraerBarra: "M3 5h18v14H3zM9 5v14M16 9l-3 3 3 3",
  expandirBarra: "M3 5h18v14H3zM9 5v14M13 9l3 3-3 3",
  herramienta: "M14 7l3 3 4-4a6 6 0 0 1-8 7.5L7 20a2.1 2.1 0 0 1-3-3l6.5-6A6 6 0 0 1 18 3z",
  selectores: "M6 4v4m0 4v8m6-16v9m0 4v3m6-16v3m0 4v9M3 8h6v4H3zM9 13h6v4H9zM15 7h6v4h-6z",
  verificar: "M8 4H5v16h14V4h-3M8 3h8v4H8zM8 14l2 2 5-5",
  correcto: "M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0zM8 12l3 3 5-6",
  atencion: "M12 3l10 17H2zM12 9v4m0 3h.01",
  error: "M8 3h8l5 5v8l-5 5H8l-5-5V8zM12 8v5m0 3h.01",
  informacion: "M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0zM12 11v5m0-8h.01",
  maximizar: "M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5",
  restaurar: "M9 4v5H4M15 4v5h5M9 20v-5H4M15 20v-5h5",
  mas: "M4.5 12h1.5M11.25 12h1.5M18 12h1.5",
  clip: "M21 12.5l-8.5 8.5a5 5 0 0 1-7-7L14 5.5a3.4 3.4 0 0 1 5 5L10.5 19a1.8 1.8 0 0 1-2.5-2.5L15.5 9",
  escudo: "M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z",
  chevron: "M6 9l6 6 6-6",
  agregar: "M12 5v14M5 12h14",
  campana: "M6 9a6 6 0 0 1 12 0c0 6 2 8 2 8H4s2-2 2-8M10 20h4",
  campanaApagada: "M6 9a6 6 0 0 1 9-5M18 9c0 6 2 8 2 8H4M10 20h4M4 4l16 16",
  ausente: "M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0zM8 12h8",
} as const;

export type NombreIcono = keyof typeof TRAZOS;

export function Icono({ nombre, clase }: { nombre: NombreIcono; clase?: string }) {
  return (
    <svg
      className={[estilos.icono, clase].filter(Boolean).join(" ")}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.6"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      focusable="false"
    >
      <path d={TRAZOS[nombre]} />
    </svg>
  );
}
