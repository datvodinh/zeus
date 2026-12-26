import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { glide, gliding, spring } from "./glide.ts";

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

function box(top: number, high = 2000): HTMLElement {
  const el = document.createElement("div");
  document.body.append(el);
  Object.defineProperty(el, "clientHeight", { value: 800, configurable: true });
  Object.defineProperty(el, "scrollHeight", { value: high, configurable: true });
  el.scrollTop = top;
  return el;
}

test("the spring comes to its place without passing it, whatever the time between two pictures", () => {
  for (const dt of [1 / 120, 1 / 60, 0.05]) {
    let [at, speed] = [0, 0];
    for (let t = 0; t < 2; t += dt) {
      const before = at;
      [at, speed] = spring(at, speed, 100, 13.7, dt);
      expect(at).toBeGreaterThanOrEqual(before);
      expect(at).toBeLessThanOrEqual(100);
    }
    expect(at).toBeCloseTo(100, 1);
  }
});

test("a glide goes from where it stands to the end, also when more arrives on the way", () => {
  const el = box(900);
  glide(el, 0.46, 2400);
  vi.advanceTimersByTime(100);
  expect(el.scrollTop).toBeGreaterThan(900);
  expect(el.scrollTop).toBeLessThan(1200);
  Object.defineProperty(el, "scrollHeight", { value: 2600, configurable: true });
  vi.advanceTimersByTime(1500);
  expect(el.scrollTop).toBe(1800);
  expect(gliding(el)).toBe(false);
});

test("from far away it starts near the end", () => {
  const el = box(0, 50_000);
  glide(el, 0.46, 2400);
  expect(el.scrollTop).toBe(50_000 - 800 - 2400);
});

test("a finger or the wheel takes over at once", () => {
  const el = box(900);
  glide(el, 0.46, 2400);
  vi.advanceTimersByTime(60);
  const at = el.scrollTop;
  el.dispatchEvent(new Event("wheel"));
  vi.advanceTimersByTime(500);
  expect([el.scrollTop, gliding(el)]).toEqual([at, false]);
});
