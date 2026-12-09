import { expect, test } from "vitest";
import { iconPaths } from "./icons.ts";

const names = Object.keys(iconPaths) as (keyof typeof iconPaths)[];

test("every icon is a path that starts with a move and holds only path commands and numbers", () => {
  expect(names.length).toBeGreaterThan(50);
  for (const n of names) {
    expect(iconPaths[n], n).toMatch(/^[Mm]/);
    expect(iconPaths[n], n).toMatch(/^[MmLlHhVvCcSsQqTtAaZz0-9 .,-]+$/);
  }
});

test("every icon stays inside the 16 px grid at its first point", () => {
  for (const n of names) {
    const m = /^[Mm]\s*(-?[\d.]+)[ ,]?(-?[\d.]+)/.exec(iconPaths[n]);
    expect(m, n).not.toBeNull();
    for (const v of [Number(m?.[1]), Number(m?.[2])]) {
      expect(v, n).toBeGreaterThanOrEqual(0);
      expect(v, n).toBeLessThanOrEqual(16);
    }
  }
});

test("the icons the components themselves draw exist", () => {
  for (const n of ["check", "chevR", "plus", "mic", "up", "pause", "warn", "doc", "more"])
    expect(names).toContain(n);
});
