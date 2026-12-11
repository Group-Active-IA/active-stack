import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ProveedorIdioma } from "../i18n/idioma";
import { TrasladoChat } from "./TrasladoChat";

afterEach(() => {cleanup(); vi.unstubAllGlobals();});

it("solo confirma la selección después de ver el destino validado", async () => {
  const enviar = vi.fn(async (route: string, init?: RequestInit) => {
    if (init?.method === "POST") {
      return Response.json({session:{id:"moved", agent:"codex"}, recoveryDirectory:"/destination/before"});
    }
    const target = new URL(route, "http://fixture").searchParams.get("target");
    return Response.json({source:"/source", targets:["/destination"], token:target ? "fixture" : undefined,
      files:target ? [{path:"tracked.txt",status:"modified"},{path:"new.txt",status:"untracked"}] : [],
      omitted:target ? [{path:"nested/file.txt",reason:"nested"}] : []});
  });
  vi.stubGlobal("fetch", enviar);
  const trasladada=vi.fn();
  render(<ProveedorIdioma inicial="es"><TrasladoChat projectId="project" id="chat" ocupado={false}
    alTrasladar={trasladada} /></ProveedorIdioma>);
  const panel=screen.getByText("Trasladar conversación").closest("details")!;
  expect(enviar).not.toHaveBeenCalled();
  panel.open=true;
  fireEvent(panel,new Event("toggle"));
  const elegir=await within(panel).findByRole("combobox",{name:"Carpeta de destino"});
  fireEvent.change(elegir,{target:{value:"/destination"}});
  expect(await within(panel).findByText("nested/file.txt")).toBeDefined();
  expect(within(panel).getByText(/Solo se copian archivos de la raíz/)).toBeDefined();
  expect(within(panel).queryByRole("checkbox",{name:"nested/file.txt"})).toBeNull();
  fireEvent.click(await within(panel).findByRole("checkbox",{name:"tracked.txt"}));
  fireEvent.click(within(panel).getByRole("button",{name:"Copiar selección y trasladar"}));
  const setup=enviar.mock.calls.find(([,opts])=>opts?.method==="POST")?.[1];
  expect(JSON.parse(String(setup?.body))).toEqual({projectId:"project", id:"chat", target:"/destination",
    token:"fixture", files:["tracked.txt"]});
  await vi.waitFor(()=>expect(trasladada).toHaveBeenCalledWith(
    {id:"moved",agent:"codex",kind:"chat"}, "/destination/before",
  ));
});
