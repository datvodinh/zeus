import { cleanup } from "@testing-library/react";
import { afterEach, beforeEach } from "vitest";
import { setWindowWidth } from "./window.ts";

// jsdom lays nothing out, so it has no scrollIntoView.
Element.prototype.scrollIntoView = () => {};

beforeEach(() => {
  setWindowWidth(390);
  history.replaceState(null, "", "/");
  localStorage.clear();
});

afterEach(() => {
  cleanup();
});
