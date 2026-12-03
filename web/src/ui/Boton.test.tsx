import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { Boton } from "./Boton";

it("centraliza los botones nativos en Boton", () => {
  const fuentes = join(process.cwd(), "src");
  const conBotonNativo = readdirSync(fuentes, { recursive: true }).filter(
    archivo => typeof archivo === "string" && archivo.endsWith(".tsx")
      && !archivo.endsWith(".test.tsx")
      && /<button\b/.test(readFileSync(join(fuentes, archivo), "utf8")),
  );
  expect(conBotonNativo.map(archivo => String(archivo).replaceAll("\\", "/"))).toEqual(["ui/Boton.tsx"]);
});

it("conserva el foco y bloquea la acción y el submit mientras está en curso", () => {
  const activar = vi.fn();
  const enviar = vi.fn();
  const vista = render(<form onSubmit={enviar}><Boton type="submit" onClick={activar}>Guardar</Boton></form>);
  const boton = screen.getByRole<HTMLButtonElement>("button", { name: "Guardar" });
  boton.focus();
  vista.rerender(<form onSubmit={enviar}><Boton type="submit" enCurso onClick={activar}>Guardar</Boton></form>);
  expect(document.activeElement).toBe(boton);
  expect(boton.getAttribute("aria-busy")).toBe("true");
  expect(boton.getAttribute("aria-disabled")).toBe("true");
  expect(boton.disabled).toBe(false);
  fireEvent.click(boton);
  expect(activar).not.toHaveBeenCalled();
  expect(enviar).not.toHaveBeenCalled();
});
