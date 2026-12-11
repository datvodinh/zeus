import { expect, test } from "vitest";
import { place, unzoom } from "./ContextMenu.tsx";
import type { MenuSpec } from "./menu.ts";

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

test("at the default size the pointer is used as it comes", () => {
  const m = spec();
  expect(unzoom(m, 1)).toBe(m);
});

test("under Text size the menu opens where the pointer is on the screen, not further out by the zoom", () => {
  const z = 1.21;
  const at = place(unzoom(spec(), z), 100, 80, 1000 / z, 700 / z);
  expect(at.left * z).toBeCloseTo(300);
  expect(at.top * z).toBeCloseTo(200);
});

test("a hold opens beside what was held, on the page's own scale", () => {
  const z = 1.1;
  const m = unzoom(spec({ touch: true }), z);
  expect(m.anchor.left * z).toBeCloseTo(242);
  expect(m.anchor.bottom * z).toBeCloseTo(181.5);
  const at = place(m, 100, 80, 1000 / z, 700 / z);
  expect(at.top * z).toBeCloseTo(181.5 + 8 * z);
});
