import { expect, test, vi } from "vitest";
import { Core } from "./core.ts";

vi.mock("../wasm/core.js", () => {
  class Wasm {
    private seen = 0;
    ingest() {
      this.seen += 1;
      return "chat:p";
    }
    markLoaded() {
      this.seen += 1;
    }
    chat(project: string) {
      return JSON.stringify({ project, seen: this.seen });
    }
  }
  return { default: () => Promise.resolve(), Core: Wasm, artifactBody: () => "{}" };
});

test("a view is built once, and again when the core took something new", () => {
  const core = new Core();
  const first = core.chat("p");
  expect(core.chat("p")).toBe(first);
  expect(core.chat("q")).toEqual({ project: "q", seen: 0 });
  core.ingest("{}");
  expect(core.chat("p")).toEqual({ project: "p", seen: 1 });
  core.markLoaded("chat:p");
  expect(core.chat("p")).toEqual({ project: "p", seen: 2 });
});
