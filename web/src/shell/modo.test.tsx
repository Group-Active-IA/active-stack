import { act, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { cambiarModo, useModo } from "./modo";

function Vista() { return <p>{useModo()}</p>; }

describe("modo", () => {
  it("arranca calmo y el cambio se guarda y se refleja", () => {
    render(<Vista />);
    expect(screen.getByText("calmo")).toBeTruthy();
    act(() => cambiarModo("detallado"));
    expect(screen.getByText("detallado")).toBeTruthy();
    expect(localStorage.getItem("active-stack.modo")).toBe("detallado");
    expect(document.documentElement.dataset.modo).toBe("detallado");
    act(() => cambiarModo("calmo"));
  });
});
