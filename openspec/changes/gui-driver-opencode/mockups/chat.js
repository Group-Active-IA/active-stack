const mensajes = document.querySelector("#mensajes");
const envio = document.querySelector("#enviar");
const estado = document.querySelector("#resultado-chat");

if (envio) {
  envio.addEventListener("submit", event => {
    event.preventDefault();
    const input = envio.querySelector("textarea");
    if (!input.value.trim()) return;
    const message = document.createElement("p");
    message.className = "mensaje usuario";
    message.textContent = input.value;
    mensajes.append(message);
    input.value = "";
    estado.textContent = "Mensaje agregado a la vista previa.";
  });
}
for (const control of document.querySelectorAll("[data-decision]")) {
  control.addEventListener("click", () => {
    estado.textContent = control.dataset.decision === "accept"
      ? "Cambio aprobado en el prototipo."
      : "Cambio rechazado en el prototipo.";
    document.querySelectorAll("[data-decision]").forEach(button => { button.disabled = true; });
  });
}
