import { beforeEach, expect, test } from "vitest";
import { clampPane, lastProject, paneOpen, setLastProject } from "./pane.ts";

beforeEach(() => {
  sessionStorage.clear();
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

test("a dragged pane is never under 360, and it leaves the main column 400", () => {
  expect(clampPane(200, 1440, 306)).toBe(360);
  expect(clampPane(520, 1440, 306)).toBe(520);
  expect(clampPane(900, 1440, 306)).toBe(734);
  expect(clampPane(900, 1000, 0)).toBe(600);
});
