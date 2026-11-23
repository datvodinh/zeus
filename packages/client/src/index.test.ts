import { describe, expect, it } from "vitest";
import { detectBackend } from "./index.ts";

describe("detectBackend", () => {
  it("defaults to wasm outside Tauri", () => {
    expect(detectBackend()).toBe("wasm");
  });
});
