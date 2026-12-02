import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { UsoAgentes } from "./UsoAgentes";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it("shows the quota provider's diagnostic and clears it after a successful retry", async () => {
  vi.stubGlobal("fetch", vi.fn()
    .mockResolvedValueOnce(Response.json({sessions: [], quotaProviders: [{id: "codex", name: "Codex"}]}))
    .mockResolvedValueOnce(Response.json({available: false, reason: "quota_subscription"}))
    .mockResolvedValueOnce(Response.json({primary: {remainingPercent: 75}, secondary: null})));
  render(<ProveedorIdioma inicial="es"><UsoAgentes /></ProveedorIdioma>);
  fireEvent.click(await screen.findByRole("button", {name: "Consultar cupo"}));
  expect((await screen.findByRole("alert")).textContent).toContain("Iniciá sesión en la CLI del agente");
  fireEvent.click(screen.getByRole("button", {name: "Consultar cupo"}));
  expect(await screen.findByText("75%")).toBeDefined();
  expect(screen.queryByRole("alert")).toBeNull();
});
