import { act, render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { cambiarTema, useTema } from "./tema";

function Vista() { return <p>{useTema()}</p>; }

it("el tema oscuro se guarda y se aplica al documento, y volver al claro lo quita", () => {
  render(<Vista />);
  expect(screen.getByText("claro")).toBeTruthy();
  act(() => cambiarTema("oscuro"));
  expect(screen.getByText("oscuro")).toBeTruthy();
  expect(document.documentElement.dataset.tema).toBe("oscuro");
  expect(localStorage.getItem("active-stack.tema")).toBe("oscuro");
  act(() => cambiarTema("claro"));
  expect(document.documentElement.dataset.tema).toBeUndefined();
});
