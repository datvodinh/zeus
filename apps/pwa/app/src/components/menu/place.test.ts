import { describe, expect, test } from "vitest";
import type { MenuSpec } from "./menu.ts";
import { place, placeReactions, unzoom } from "./place.ts";

const rect = (left: number, top: number, width: number, height: number) =>
  ({ left, top, width, height, right: left + width, bottom: top + height }) as DOMRect;

const spec = (over: Partial<MenuSpec> = {}): MenuSpec => ({
  x: 300,
  y: 200,
  anchor: rect(242, 121, 121, 60.5),
  touch: false,
  items: [],
  ...over,
});

describe("where a menu opens", () => {
  test("a hold: under what was held, on that side, or over it when there is no room below", () => {
    const right = spec({ touch: true, anchor: rect(200, 100, 170, 60) });
    expect(place(right, 250, 300, 390, 844)).toEqual({ left: 120, top: 172 });
    const low = spec({ touch: true, anchor: rect(20, 700, 200, 60) });
    expect(place(low, 250, 300, 390, 844)).toEqual({ left: 20, top: 388 });
  });

  test("a right click: at the pointer, to its other side near the window's edge", () => {
    expect(place(spec(), 100, 80, 1000, 700)).toEqual({ left: 300, top: 200 });
    expect(place(spec({ x: 980, y: 690 }), 100, 80, 1000, 700)).toEqual({ left: 880, top: 608 });
  });

  test("a button: under it on the desk, over the button itself on a phone", () => {
    const from = document.createElement("button");
    const m = spec({ from, anchor: rect(342, 58, 44, 44) });
    expect(place(m, 200, 150, 402, 874)).toEqual({ left: 186, top: 108 });
    expect(place(m, 200, 150, 402, 874, true)).toEqual({ left: 186, top: 58 });
  });

  test("reactions stand over what was held, or over the menu when that is above it", () => {
    const m = spec({ touch: true, anchor: rect(20, 300, 200, 60) });
    expect(placeReactions(m, { left: 20, top: 372 }, { w: 240, h: 48 }, 402)).toEqual({ left: 20, top: 240 });
    expect(placeReactions(m, { left: 20, top: 200 }, { w: 240, h: 48 }, 402)).toEqual({ left: 20, top: 140 });
  });

  test("under Text size it opens where the pointer is on the screen, not further out by the zoom", () => {
    const z = 1.21;
    const at = place(unzoom(spec(), z), 100, 80, 1000 / z, 700 / z);
    expect(at.left * z).toBeCloseTo(300);
    expect(at.top * z).toBeCloseTo(200);
  });

  test("under Text size a hold opens beside what was held, on the page's own scale", () => {
    const z = 1.1;
    const m = unzoom(spec({ touch: true }), z);
    expect(m.anchor.left * z).toBeCloseTo(242);
    expect(m.anchor.bottom * z).toBeCloseTo(181.5);
    const at = place(m, 100, 80, 1000 / z, 700 / z);
    expect(at.top * z).toBeCloseTo(181.5 + 12 * z);
  });
});
