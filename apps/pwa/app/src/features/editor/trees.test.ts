import type { EditorTree } from "@app/protocol";
import { describe, expect, it } from "vitest";
import { groupTrees, liveTrees, oldDaemonMachine, openTrees, pickMachine, type Tree } from "./trees.ts";

const tree = (thread: string, machine: string, state = "working"): EditorTree =>
  ({
    thread,
    title: `T ${thread}`,
    state,
    active: false,
    machine,
    machineName: `${machine}-name`,
    branch: `thread/${thread}`,
    finished: false,
  }) as EditorTree;

const trees: Tree[] = liveTrees(
  [
    tree("a", "m1"),
    tree("b", "m1", "done"),
    tree("c", "m2"),
    tree("d", "m2"),
    tree("e", "m2", "failed"),
    tree("f", ""),
  ],
  [{ id: "a", title: "Fix login", state: "working", active: true, harness: "claude-code" }],
);

describe("the editor's trees", () => {
  it("takes the live thread over the broker's record and leaves out a thread that never ran", () => {
    expect(trees.map((t) => t.thread)).toEqual(["a", "b", "c", "d", "e"]);
    expect(trees[0]).toMatchObject({
      title: "Fix login",
      active: true,
      harness: "claude-code",
      finished: false,
    });
    expect(trees[1]?.finished).toBe(true);
  });

  it("opens on the computer that holds most unfinished trees, the thread's, or the one asked", () => {
    expect(pickMachine(trees, ["m1", "m2"])).toBe("m2");
    expect(pickMachine(trees, ["m1"])).toBe("m1");
    expect(pickMachine(trees, ["m1", "m2"], "a")).toBe("m1");
    expect(pickMachine(trees, ["m2"], "a")).toBe("");
    expect(pickMachine(trees, ["m1", "m2"], undefined, "m1")).toBe("m1");
    expect(pickMachine(trees, ["m3"])).toBe("");
  });

  it("opens the thread's tree alone, or the computer's unfinished ones until finished are shown", () => {
    expect(openTrees(trees, "m1", "a")).toEqual(["a"]);
    expect(openTrees(trees, "m2")).toEqual(["c", "d"]);
    expect(openTrees(trees, "m2", undefined, true)).toEqual(["c", "d", "e"]);
  });

  it("groups this computer's trees first and the others apart, finished ones hidden behind a count", () => {
    const g = groupTrees(trees, "m1", false);
    expect(g.here.map((t) => t.thread)).toEqual(["a"]);
    expect(g.elsewhere.map((t) => t.thread)).toEqual(["c", "d"]);
    expect(g.finished).toBe(2);
    expect(groupTrees(trees, "m1", true).here.map((t) => t.thread)).toEqual(["a", "b"]);
  });
});

describe("the editor's computer when the trees cannot be listed", () => {
  it("is the thread's latest run's computer, while it offers an editor", () => {
    expect(oldDaemonMachine(["m1", "m2"], "t1", "m2", "")).toBe("m2");
    expect(oldDaemonMachine(["m1"], "t1", "m2", "")).toBe("");
    expect(oldDaemonMachine(["m1"], "t1", "", "m1")).toBe("");
  });
  it("is the one asked for, else the first that offers an editor, for the project", () => {
    expect(oldDaemonMachine(["m1", "m2"], undefined, "", "m2")).toBe("m2");
    expect(oldDaemonMachine(["m1", "m2"], undefined, "", "m9")).toBe("m1");
    expect(oldDaemonMachine([], undefined, "", "")).toBe("");
  });
});
