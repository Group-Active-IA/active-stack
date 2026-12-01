document.querySelector("details").open = matchMedia("(min-width: 701px)").matches;
const estado = document.querySelector("#estado");
const dialogo = document.querySelector("dialog");
const actualizar = document.querySelector("#actualizar");

document.querySelector("#buscar").onclick = () => {
  estado.textContent = "Actualización de ejemplo disponible.";
  actualizar.hidden = false;
};
actualizar.onclick = () => dialogo.showModal();
document.querySelector("#verificar").onclick = () => {
  document.querySelector("#resultados").hidden = false;
  document.querySelector("#registro li").textContent = "Verificación de ejemplo completada.";
};
dialogo.onclose = () => {
  if (dialogo.returnValue === "continuar") estado.textContent = "Confirmación simulada. El ejecutable no se modificó.";
  dialogo.returnValue = "";
};
