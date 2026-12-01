import axe from "axe-core";

// Comprobación de accesibilidad automática. El contraste de color no se puede medir
// en jsdom: lo cubre styles/contraste.test.ts sobre los tokens.
export async function violaciones(elemento: Element): Promise<string[]> {
  const resultado = await axe.run(elemento, { rules: { "color-contrast": { enabled: false } } });
  return resultado.violations.map((v) => `${v.id}: ${v.help} (${v.nodes.length})`);
}
