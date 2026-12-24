import type { OutputItem } from "@app/protocol";
import { expect, test } from "vitest";
import { pullOf, tilesOf } from "./pulls.ts";

const made = (thread: string, ms: number, kind: string, url: string) =>
  ({
    thread,
    threadTitle: `Title of ${thread}`,
    createdMs: BigInt(ms),
    output: { id: `o${ms}`, kind, name: url, url },
  }) as unknown as OutputItem;

const pull = "https://github.com/Acme/Site/pull/7";

test("a pull request several threads worked on is one row, the newest first; a link stays one for each, a file is no link", () => {
  const tiles = tilesOf([
    made("t1", 1, "pr", pull),
    made("t2", 3, "pr", pull),
    made("t2", 4, "pr", pull),
    made("t1", 2, "link", "https://x.example"),
    made("t2", 5, "link", "https://x.example"),
    made("t2", 6, "file", "project:outputs/report.md"),
  ]);
  expect(tiles.map((t) => [t.output.kind, t.threads.map((x) => x.id)])).toEqual([
    ["link", ["t2"]],
    ["pr", ["t2", "t1"]],
    ["link", ["t1"]],
  ]);
});

test("a pull request's address names its repository in lower case, anything else names none", () => {
  expect(pullOf(pull)).toEqual({ repo: "acme/site", number: 7 });
  expect(pullOf("https://github.com/acme/site/issues/7")).toBeUndefined();
});
