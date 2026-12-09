import { cleanup } from "@testing-library/react";
import { afterEach, beforeEach } from "vitest";
import { setWindowWidth } from "./window.ts";

beforeEach(() => {
  setWindowWidth(390);
  history.replaceState(null, "", "/");
  localStorage.clear();
});

afterEach(() => {
  cleanup();
});
