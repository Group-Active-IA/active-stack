document.querySelector("details").open = matchMedia("(min-width: 701px)").matches;
const dialogo = document.querySelector("dialog");
const resultado = document.querySelector("#resultado");
document.querySelector("#revisar").onclick = () => {
  const accion = document.querySelector("#accion").value;
  const agente = document.querySelector("#agente").value;
  document.querySelector("#seleccion").textContent = accion + " · " + agente;
  dialogo.showModal();
};
dialogo.onclose = () => {
  if (dialogo.returnValue === "aplicar") {
    resultado.textContent = "Simulación completada. El prototipo no modificó archivos.";
    resultado.hidden = false;
  }
  dialogo.returnValue = "";
};
