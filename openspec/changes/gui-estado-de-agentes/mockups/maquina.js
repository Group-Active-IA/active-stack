
document.querySelector("details").open = matchMedia("(min-width: 701px)").matches;
const tabs = [...document.querySelectorAll("[data-panel]")];
for (const tab of tabs) {
  tab.addEventListener("click", () => {
    for (const control of tabs) {
      const selected = control === tab;
      control.setAttribute("aria-pressed", String(selected));
      document.getElementById(control.dataset.panel).hidden = !selected;
    }
  });
}
