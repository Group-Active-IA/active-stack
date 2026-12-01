document.querySelector("details").open = matchMedia("(min-width: 701px)").matches;
const tabs = [...document.querySelectorAll("[data-view]")];
for (const tab of tabs) {
  tab.onclick = () => {
    for (const button of tabs) {
      const active = button === tab;
      button.setAttribute("aria-pressed", String(active));
      document.getElementById(button.dataset.view).hidden = !active;
    }
  };
}
