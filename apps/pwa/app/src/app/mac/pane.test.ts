import { beforeEach, expect, test } from "vitest";
import { lastProject, paneOpen, setLastProject, setPaneOpen } from "./pane.ts";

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
