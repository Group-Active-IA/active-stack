document.querySelector("details").open = matchMedia("(min-width: 701px)").matches;

const opciones = [...document.querySelectorAll("[data-pick]")];
const paneles = [...document.querySelectorAll("[data-origin]")];
const dialogo = document.querySelector("dialog");

for (const opcion of opciones) {
  opcion.addEventListener("click", () => {
    for (const boton of opciones) {
      boton.setAttribute("aria-pressed", String(boton === opcion));
    }
    for (const panel of paneles) {
      panel.hidden = panel.id !== opcion.dataset.pick;
    }
  });
}

for (const boton of document.querySelectorAll(".cancelar")) {
  boton.addEventListener("click", () => opciones[0].click());
}

function verConfirmacion(titulo) {
  document.querySelector("#dialog-title").textContent = titulo;
  dialogo.showModal();
}

document.querySelector("#elegir").addEventListener("click", () => verConfirmacion("Elegir carpeta"));
for (const boton of document.querySelectorAll("[data-action]")) {
  boton.addEventListener("click", () => verConfirmacion(boton.dataset.action));
}
