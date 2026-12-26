import { expect, test } from "vitest";
import { file } from "../../../test/files.ts";
import { folders } from "./MoveSheet.tsx";

test("a file moves to every folder that holds one, outside Recently Deleted and Memory, A to Z", () => {
  const all = ["b/c/x.md", "a/y.md", "top.md", ".trash/old/z.md", "memory/rules.md"].map((p) => file(p));
  expect(folders(all)).toEqual(["a", "b", "b/c"]);
});
