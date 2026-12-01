const SESSION_KEY = "active-stack.gui.session";
export const SESSION_HEADER = "X-Active-Stack-Session";

// Restrict the tab token to API requests to the panel's own origin.
export function fetchAPI(path: string, init: RequestInit = {}, fetcher: typeof fetch = fetch): Promise<Response> {
  const target = new URL(path, window.location.origin);
  if (target.origin !== window.location.origin || !target.pathname.startsWith("/api/")) {
    return Promise.reject(new Error("Invalid GUI API URL"));
  }
  const headers = new Headers(init.headers);
  const token = sessionStorage.getItem(SESSION_KEY);
  if (token) headers.set(SESSION_HEADER, token);
  return fetcher(target.pathname + target.search, { ...init, credentials: "same-origin", headers, redirect: "error" });
}
