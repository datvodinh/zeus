import type { Output } from "@app/protocol";
import { describe, expect, it } from "vitest";
import { type Item, pullOf, tilesOf } from "./pulls.ts";

const item = (id: string, kind: string, url: string, thread: string, createdMs: number): Item => ({
  output: { id, kind, name: id, url, blob: "" } as Output,
  thread,
  threadTitle: `T ${thread}`,
  createdMs,
  project: "p1",
});

describe("outputs", () => {
  it("reads the pull request a GitHub link names", () => {
    expect(pullOf("https://github.com/Acme/Web/pull/462")).toEqual({ repo: "acme/web", number: 462 });
    expect(pullOf("https://github.com/acme/web/blob/main/a.md")).toBeUndefined();
  });

  it("shows a pull request two threads recorded once, with both threads, newest first", () => {
    const tiles = tilesOf([
      item("o1", "pr", "https://github.com/acme/web/pull/462", "t1", 1),
      item("o2", "file", "project:report.md", "t2", 2),
      item("o3", "pr", "https://github.com/acme/web/pull/462", "t2", 3),
      item("o4", "pr", "https://github.com/acme/web/pull/462", "t2", 4),
    ]);
    expect(tiles.map((t) => t.key)).toEqual(["https://github.com/acme/web/pull/462", "t2:o2"]);
    expect(tiles[0]?.threads.map((t) => t.id)).toEqual(["t2", "t1"]);
  });
});
