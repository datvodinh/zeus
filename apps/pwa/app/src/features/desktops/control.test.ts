import { expect, test } from "vitest";
import { withMods } from "./control.ts";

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
