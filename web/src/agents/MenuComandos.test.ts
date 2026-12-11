import { describe, expect, it } from "vitest";
import { comandosFiltrados, insertarComando } from "./MenuComandos";
import type { ComandoChat } from "./chatApi";

const lista: ComandoChat[] = [
  {name: "review", kind: "command", stack: false},
  {name: "reviewer", kind: "skill", stack: false, trigger: "$"},
  {name: "deploy", kind: "skill", stack: false, trigger: "$"},
];
const nombres = (texto: string, cursor?: number) => comandosFiltrados(lista, texto, cursor).map(c => `${c.trigger ?? "/"}${c.name}`);

describe("comandosFiltrados", () => {
  it("keeps «/» only at the start of the message and without spaces", () => {
    expect(nombres("/rev")).toEqual(["/review", "$reviewer"]);
    expect(nombres("/rev algo")).toEqual([]);
    expect(nombres("hola /rev")).toEqual([]);
  });
  it("opens the skills menu for a $token anywhere, at the cursor", () => {
    expect(nombres("$rev")).toEqual(["$reviewer"]);
    expect(nombres("por favor usá $rev")).toEqual(["$reviewer"]);
    expect(nombres("usá $rev y después más", 8)).toEqual(["$reviewer"]);
    expect(nombres("usá $rev y después más", 22)).toEqual([]);
    expect(nombres("usá $")).toEqual(["$reviewer", "$deploy"]);
  });
  it("ignores a $ inside a word or a cursor right before the $", () => {
    expect(nombres("precio US$5")).toEqual([]);
    expect(nombres("usá $rev", 4)).toEqual([]);
  });
});

describe("insertarComando", () => {
  const skill = lista[1]!;
  it("replaces only the token at the cursor", () => {
    expect(insertarComando("por favor usá $rev ahora", 18, skill)).toEqual({texto: "por favor usá $reviewer ahora", cursor: 24});
    expect(insertarComando("usá $rev", 8, skill)).toEqual({texto: "usá $reviewer ", cursor: 14});
  });
  it("replaces the whole text for a slash command", () => {
    expect(insertarComando("/re", 3, lista[0]!)).toEqual({texto: "/review ", cursor: 8});
  });
});
