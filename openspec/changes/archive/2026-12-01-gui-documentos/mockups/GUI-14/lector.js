document.querySelector("details").open = matchMedia("(min-width: 701px)").matches;
const files = [...document.querySelectorAll("[data-file]")];
for (const button of files) {
  button.onclick = () => {
    for (const file of files) {
      const selected = file === button;
      file.setAttribute("aria-pressed", String(selected));
      document.getElementById(file.dataset.file).hidden = !selected;
    }
  };
}
document.querySelector("#vista-enlace").onclick = () => document.querySelector("dialog").showModal();
