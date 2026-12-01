"use strict";

const sessionKey = "active-stack.gui.session";
const sessionHeader = "X-Active-Stack-Session";

// Exchange the one-time code for a cookie and a same-origin tab token.
async function connect() {
  const status = document.getElementById("status");
  const code = new URLSearchParams(location.hash.slice(1)).get("code");
  if (code) history.replaceState(null, "", location.pathname);
  try {
    if (code) {
      const exchange = await fetch("/api/v1/auth/exchange", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ code }),
      });
      const token = exchange.headers.get(sessionHeader);
      if (!exchange.ok || !token) throw new Error("exchange denied");
      sessionStorage.setItem(sessionKey, token);
    }
    const token = sessionStorage.getItem(sessionKey);
    if (!token) throw new Error("missing session");
    const response = await fetch("/api/v1/meta", { headers: { [sessionHeader]: token } });
    if (!response.ok) throw new Error("session denied");
    if (status.dataset.app === "true") {
      location.replace("/app/");
      return;
    }
    const meta = await response.json();
    status.textContent = status.dataset.connected + " " + meta.version;
  } catch {
    try {
      sessionStorage.removeItem(sessionKey);
    } catch {
      // Storage may be unavailable in this browser.
    }
    status.textContent = status.dataset.failed;
  }
}

addEventListener("hashchange", connect);
connect();
