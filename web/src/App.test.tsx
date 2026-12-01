import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { App } from "./App";

afterEach(cleanup);

describe("App", () => {
  it("se monta y muestra el título", () => {
    render(<App />);
    expect(screen.getByRole("heading", { level: 1, name: "Active Stack" })).toBeDefined();
  });
});
