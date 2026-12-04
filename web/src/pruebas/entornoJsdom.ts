// jsdom no calcula layout: la grilla de bloques necesita un ancho medible y un
// ResizeObserver para renderizar. Valores fijos, solo para las pruebas.
class ObservadorFalso {
  observe() {}
  unobserve() {}
  disconnect() {}
}

if (typeof globalThis.ResizeObserver === "undefined") {
  globalThis.ResizeObserver = ObservadorFalso as unknown as typeof ResizeObserver;
}
Object.defineProperty(HTMLElement.prototype, "offsetWidth", { configurable: true, value: 1200 });
