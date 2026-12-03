import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import { Campo } from "./Campo";

afterEach(cleanup);

it("asocia la etiqueta de cada campo, conserva sus atributos y aplica validación nativa", () => {
  render(<form>
    <Campo etiqueta="Repositorio" type="url" required />
    <Campo como="textarea" etiqueta="Intención" aria-invalid="true" maxLength={8} />
    <Campo como="select" etiqueta="Agente" defaultValue="codex" disabled>
      <option value="codex">Codex</option>
    </Campo>
    <Campo etiqueta="Evidencia" type="file" accept=".json" />
  </form>);

  const url = screen.getByRole<HTMLInputElement>("textbox", { name: "Repositorio" });
  expect(url.checkValidity()).toBe(false);
  fireEvent.change(url, { target: { value: "https://example.org/repo" } });
  expect(url.checkValidity()).toBe(true);

  const intencion = screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Intención" });
  expect(intencion.getAttribute("aria-invalid")).toBe("true");
  expect(intencion.maxLength).toBe(8);

  const agente = screen.getByRole<HTMLSelectElement>("combobox", { name: "Agente" });
  expect(agente.value).toBe("codex");
  expect(agente.disabled).toBe(true);

  const archivo = screen.getByLabelText<HTMLInputElement>("Evidencia");
  expect(archivo.type).toBe("file");
  expect(archivo.accept).toBe(".json");
});
