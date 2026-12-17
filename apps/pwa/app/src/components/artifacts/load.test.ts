import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { openPage, resetPages } from "./load.ts";

let signed = 0;

beforeEach(() => {
  signed = 0;
  resetPages();
  vi.useFakeTimers();
  vi.stubGlobal(
    "fetch",
    vi.fn(() => {
      signed += 1;
      return Promise.resolve(
        Response.json({ url: `https://content.example/c/t${signed}/`, expires_ms: Date.now() + 3_600_000 }),
      );
    }),
  );
});

afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

test("the row and the viewer share a page's address for a minute, then the broker signs another", async () => {
  expect(await openPage("p1", "board", 1)).toBe("https://content.example/c/t1/");
  vi.advanceTimersByTime(59_000);
  expect(await openPage("p1", "board", 1)).toBe("https://content.example/c/t1/");
  expect(await openPage("p1", "board", 2)).toBe("https://content.example/c/t2/");
  vi.advanceTimersByTime(2_000);
  expect(await openPage("p1", "board", 1)).toBe("https://content.example/c/t3/");
});
