/* Nombre de marca de Active Stack. Para renombrar, cambiá solo esta constante. */
(function () {
  var BRAND_NAME = "Active Stack";
  window.ACTIVE_STACK_BRAND = BRAND_NAME;
  function bind() {
    var nodes = document.querySelectorAll("[data-brand-name]");
    for (var i = 0; i < nodes.length; i++) nodes[i].textContent = BRAND_NAME;
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", bind);
  else bind();
})();
