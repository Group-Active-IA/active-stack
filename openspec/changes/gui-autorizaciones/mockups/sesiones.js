
document.querySelector("details").open = matchMedia("(min-width: 701px)").matches;
const modo = document.querySelector("#modo");
if (modo) modo.onchange = () => {
  document.querySelector("#sdd").hidden = modo.value !== "SDD";
  document.querySelector("#odd").hidden = modo.value !== "ODD";
};
const reconectar = document.querySelector("#reconectar");
if (reconectar) reconectar.onclick = () => {
  document.querySelector("#estado-sesion").textContent = "Reconectada · Sesión recuperada";
  reconectar.disabled = true;
};
const dialogo = document.querySelector("dialog");
const abrir = document.querySelector("#confirmar");
if (abrir) abrir.onclick = () => dialogo.showModal();
