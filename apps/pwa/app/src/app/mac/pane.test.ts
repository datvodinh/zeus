import { beforeEach, expect, test } from "vitest";
import {
  clampPane,
  lastProject,
  paneOpen,
  paneWidth,
  setLastProject,
  setPaneOpen,
  setPaneWidth,
} from "./pane.ts";

beforeEach(() => {
  sessionStorage.clear();
});

test("the pane starts closed and remembers being opened and closed for this window", () => {
  expect(paneOpen()).toBe(false);
  setPaneOpen(true);
  expect(paneOpen()).toBe(true);
  setPaneOpen(false);
  expect(paneOpen()).toBe(false);
});

test("a value another build left in storage counts as closed", () => {
  sessionStorage.setItem("pane", "true");
  expect(paneOpen()).toBe(false);
});

test("the last project is kept across windows, and an empty id does not erase it", () => {
  expect(lastProject()).toBe("");
  setLastProject("p4");
  expect(lastProject()).toBe("p4");
  setLastProject("");
  expect(lastProject()).toBe("p4");
  setLastProject("p5");
  expect(lastProject()).toBe("p5");
});

test("the pane is 450 wide until you drag it, and the width you leave it at is kept across windows", () => {
  expect(paneWidth()).toBe(450);
  setPaneWidth(612.4);
  expect(paneWidth()).toBe(612);
  localStorage.setItem("paneWidth", "wide");
  expect(paneWidth()).toBe(450);
});

test("a dragged pane is never under 360, and it leaves the main column 400", () => {
  expect(clampPane(200, 1440, 306)).toBe(360);
  expect(clampPane(520, 1440, 306)).toBe(520);
  expect(clampPane(900, 1440, 306)).toBe(734);
  expect(clampPane(900, 1000, 0)).toBe(600);
});

test("in a window too narrow for both, the pane keeps its 360", () => {
  expect(clampPane(450, 700, 0)).toBe(360);
});
