import { render } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { Turning } from "./Turning.tsx";

const heights = { offsetHeight: 400, clientHeight: 600, offsetWidth: 300 };

beforeEach(() => {
  vi.useFakeTimers();
  Element.prototype.animate = vi.fn();
  for (const [name, value] of Object.entries(heights))
    Object.defineProperty(HTMLElement.prototype, name, { value, configurable: true });
});
afterEach(() => {
  vi.useRealTimers();
  Reflect.deleteProperty(Element.prototype, "animate");
  for (const name of Object.keys(heights)) Reflect.deleteProperty(HTMLElement.prototype, name);
});

const tab = (at: number, words: string) => (
  <div data-testid="room">
    <Turning at={at}>
      <p data-testid={words}>{words}</p>
    </Turning>
  </div>
);

test("a tab's page that was left stays under the next one, out of reach, until it has faded", async () => {
  const { getByTestId, queryByTestId, rerender } = render(tab(0, "threads"));
  rerender(tab(1, "files"));
  await Promise.resolve();
  const room = getByTestId("room");
  const [old, now] = room.children as unknown as [HTMLElement, HTMLElement];
  expect(room.children).toHaveLength(2);
  expect(old.textContent).toBe("threads");
  expect(old.inert).toBe(true);
  expect(queryByTestId("threads")).toBeNull();
  expect(now.contains(getByTestId("files"))).toBe(true);
  expect(old.style.height).toBe("400px");
  vi.advanceTimersByTime(300);
  expect(room.textContent).toBe("files");
});

test("with reduced motion the next page takes its place at once", async () => {
  vi.stubGlobal("matchMedia", (query: string) => ({ matches: query.includes("reduced-motion") }));
  const { getByTestId, rerender } = render(tab(0, "threads"));
  rerender(tab(1, "files"));
  await Promise.resolve();
  expect(getByTestId("room").textContent).toBe("files");
  vi.unstubAllGlobals();
});
