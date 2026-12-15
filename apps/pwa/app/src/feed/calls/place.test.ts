import { expect, test } from "vitest";
import { place } from "./place.ts";

const win = { w: 1280, h: 800 };
const base = { win, natural: 300, width: 420, floor: 700, ceil: 130, minLeft: 320 };
const line = (top: number, left = 846) => ({ top, bottom: top + 36, left, textW: 180 });

test("it opens under the line, its arrow on the line's words", () => {
  const p = place({ ...base, line: line(200) });
  expect(p).toMatchObject({ up: false, top: 246, height: 300, width: 420 });
  expect(p.left + p.arrow + 11).toBe(846 + 90);
});

test("a line near the composer opens it above, ending over the line", () => {
  const p = place({ ...base, line: line(600) });
  expect(p.up).toBe(true);
  expect(p.top + p.height).toBe(590);
});

test("it never reaches the composer or the bar: what does not fit scrolls inside", () => {
  const down = place({ ...base, natural: 900, line: line(200) });
  expect(down.top + down.height).toBe(690);
  const up = place({ ...base, natural: 900, line: line(600) });
  expect(up).toMatchObject({ up: true, top: 140 });
});

test("with little room under the line and more over it, it opens above", () => {
  expect(place({ ...base, line: line(420) }).up).toBe(true);
  expect(place({ ...base, natural: 200, line: line(420) }).up).toBe(false);
});

test("it stays in the window and off the sidebar, and the arrow stays on its edge", () => {
  const right = place({ ...base, width: 640, line: line(200, 1100) });
  expect(right.left).toBe(1280 - 640 - 14);
  expect(right.arrow).toBeLessThanOrEqual(640 - 40);
  const left = place({ ...base, line: line(200, 250) });
  expect(left.left).toBe(334);
  expect(left.arrow).toBe(18);
});

test("a window narrower than the page gets the width it has", () => {
  const p = place({ ...base, win: { w: 600, h: 800 }, minLeft: 0, width: 640, line: line(200, 20) });
  expect(p).toMatchObject({ width: 572, left: 14 });
});
