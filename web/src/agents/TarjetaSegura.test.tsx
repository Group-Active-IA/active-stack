import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { TarjetaSegura } from "./TarjetaSegura";

function Rota(): never { throw new Error("x"); }

describe("TarjetaSegura", () => {
  it("aisla la tarjeta rota y deja ver las demás", () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    render(<><TarjetaSegura aviso="No se pudo mostrar"><Rota /></TarjetaSegura><TarjetaSegura aviso="x"><p>bien</p></TarjetaSegura></>);
    expect(screen.getByText("No se pudo mostrar")).toBeTruthy();
    expect(screen.getByText("bien")).toBeTruthy();
  });
});
