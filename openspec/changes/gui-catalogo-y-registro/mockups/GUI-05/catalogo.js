const menu = document.querySelector("details");
menu.open = matchMedia("(min-width: 701px)").matches;

const filtros = [...document.querySelectorAll("[data-filter]")];
const arneses = [...document.querySelectorAll("[data-type]")];
const sinResultados = document.querySelector("#sin-resultados");

for (const filtro of filtros) {
  filtro.addEventListener("click", () => {
    for (const boton of filtros) {
      boton.setAttribute("aria-pressed", String(boton === filtro));
    }
    for (const arnes of arneses) {
      arnes.hidden = Boolean(filtro.dataset.filter) && arnes.dataset.type !== filtro.dataset.filter;
    }
    sinResultados.hidden = arneses.some(arnes => !arnes.hidden);
  });
}
