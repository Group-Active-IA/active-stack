import { afterEach, expect, it, vi } from "vitest";
import { fetchAPI, SESSION_HEADER } from "./api";

afterEach(() => sessionStorage.clear());

it("adds the tab token to the same-origin API without following redirects", async () => {
  sessionStorage.setItem("active-stack.gui.session", "test-factor");
  const fetcher = vi.fn<typeof fetch>().mockResolvedValue(new Response());
  await fetchAPI("/api/v1/machine?state=current", {}, fetcher);
  const [path, init] = fetcher.mock.calls[0];
  expect(path).toBe("/api/v1/machine?state=current");
  expect(init).toMatchObject({ credentials: "same-origin", redirect: "error" });
  expect(new Headers(init?.headers).get(SESSION_HEADER)).toBe("test-factor");
  await expect(fetchAPI("https://example.invalid/api/v1/machine", {}, fetcher)).rejects.toThrow();
  await expect(fetchAPI("/app/", {}, fetcher)).rejects.toThrow();
  expect(fetcher).toHaveBeenCalledTimes(1);
});
