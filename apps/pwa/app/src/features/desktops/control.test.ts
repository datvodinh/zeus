import { expect, test } from "vitest";
import { modGlyphs, moveBy, withMods } from "./control.ts";

test.each([
  [
    "a typed letter with nothing held stays typed",
    { action: "type", text: "a" },
    [],
    { action: "type", text: "a" },
    false,
  ],
  [
    "a typed letter with ⌘ held is the key ⌘a",
    { action: "type", text: "a" },
    ["cmd"],
    { action: "key", text: "a", mods: ["cmd"] },
    true,
  ],
  [
    "typed words are typed even with a modifier",
    { action: "type", text: "ab" },
    ["ctrl"],
    { action: "type", text: "ab" },
    false,
  ],
  [
    "a key carries the modifiers in the bar's order",
    { action: "key", text: "tab" },
    ["cmd", "ctrl"],
    { action: "key", text: "tab", mods: ["ctrl", "cmd"] },
    true,
  ],
  [
    "a click carries them",
    { action: "click", x: 1, y: 2 },
    ["shift"],
    { action: "click", x: 1, y: 2, mods: ["shift"] },
    true,
  ],
  [
    "a key with nothing held has no mods",
    { action: "key", text: "esc" },
    [],
    { action: "key", text: "esc" },
    true,
  ],
  [
    "a scroll does not spend a held modifier",
    { action: "scroll", dy: 3 },
    ["cmd"],
    { action: "scroll", dy: 3 },
    false,
  ],
] as const)("%s", (_, e, mods, want, spends) => {
  expect(withMods({ ...e }, new Set(mods))).toEqual({ e: want, spends });
});

test("the status line shows held modifiers as glyphs in the bar's order", () => {
  expect(modGlyphs(new Set(["cmd", "ctrl"]))).toBe("⌃⌘");
  expect(modGlyphs(new Set())).toBe("");
});

test("the trackpad moves the cursor 1.6 times faster than the picture would, and keeps it on the desktop", () => {
  const size = { width: 1280, height: 800 };
  expect(moveBy({ x: 640, y: 400 }, { x: 10, y: -5 }, 640, size)).toEqual({ x: 672, y: 384 });
  expect(moveBy({ x: 5, y: 5 }, { x: -100, y: -100 }, 640, size)).toEqual({ x: 0, y: 0 });
  expect(moveBy({ x: 1270, y: 790 }, { x: 100, y: 100 }, 640, size)).toEqual({ x: 1280, y: 800 });
});
