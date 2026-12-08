import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import "./styles/fuentes.css";
import "./styles/global.css";
import { aplicarTemaGuardado } from "./shell/tema";
import "./styles/tailwind.css";

const raiz = document.getElementById("root");
if (!raiz) {
  throw new Error("Falta el elemento #root en index.html");
}

aplicarTemaGuardado();
createRoot(raiz).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
