"use strict";

// Exchanges the one-time code of the address for a session cookie, then checks
// the session against the server.
async function connect() {
  const status = document.getElementById("status");
  const code = new URLSearchParams(location.hash.slice(1)).get("code");
  // The code leaves the address bar and the history before anything else.
  if (code) history.replaceState(null, "", location.pathname);
  try {
    if (code) {
      await fetch("/api/v1/auth/exchange", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ code }),
      });
    }
    // A used code is not an error when this browser already has the session.
    const response = await fetch("/api/v1/meta");
    if (!response.ok) throw new Error(String(response.status));
    if (status.dataset.app === "true") {
      location.replace("/app/");
      return;
    }
    const meta = await response.json();
    status.textContent = status.dataset.connected + " " + meta.version;
  } catch {
    status.textContent = status.dataset.failed;
  }
}

// A new address pasted in this tab only changes the fragment.
addEventListener("hashchange", connect);
connect();
