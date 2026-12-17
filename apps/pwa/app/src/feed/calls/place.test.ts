import { expect, test } from "vitest";
import { place } from "./place.ts";

const win = { w: 1280, h: 800 };
const base = { win, natural: 300, width: 420, floor: 700, ceil: 130, minLeft: 320 };
const line = (top: number, left = 846) => ({ top, bottom: top + 36, left, textW: 180 });

test("it never reaches the composer or the bar: what does not fit scrolls inside", () => {
  const down = place({ ...base, natural: 900, line: line(200) });
  expect(down.top + down.height).toBe(690);
  const up = place({ ...base, natural: 900, line: line(600) });
  expect(up).toMatchObject({ up: true, top: 140 });
});
