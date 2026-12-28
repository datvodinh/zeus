import { describe, expect, test } from "vitest";
import { item, messageItem, relayItem, toolItem } from "../test/feedItems.ts";
import { threadVm } from "../test/vm.ts";
import { fold } from "./calls/group.ts";
import { hang, NEAR } from "./hang.ts";

const S = 1000;
const at = (tsMs: number, id?: string) => ({ tsMs, ...(id ? { id } : {}) });
const said = (id: string, s: number) => messageItem({ ...at(s * S, id), text: id });
const yours = (id: string, s: number) => messageItem({ ...at(s * S, id), author: "human", text: id });
const report = (id: string, s: number) =>
  messageItem({ ...at(s * S, id), author: "thread", thread: "t9", text: id });
const started = (id: string, s: number, scheduleLabel = "") => ({
  ...item("thread", { thread: threadVm({ id, scheduleLabel }) }),
  ...at(s * S, `card:${id}`),
});
const told = (id: string, s: number) => relayItem({ ...at(s * S, id), thread: "t1", threadTitle: "Fix it" });
const step = (id: string, s: number) => toolItem({ ...at(s * S, id), native: "Bash" });

/** Each row by its id, with what hangs under it and the id it keeps; lines on their own stand between brackets. */
const drawn = (items: Parameters<typeof fold>[0]) =>
  hang(fold(items, false)).map((r) => {
    if (r.type === "lines") return `[${r.lines.map((l) => l.id).join(" ")}]`;
    if (r.type === "calls") return r.entries.map((e) => e.id).join("+");
    if (r.type !== "message" || !r.lines) return r.id;
    return `${r.id}(${r.lines.map((l) => l.id).join(" ")})${r.came ? `=${r.came}` : ""}`;
  });

describe("what hangs under the coordinator's words", () => {
  test.each([
    ["a thread it starts after its words", [said("m1", 0), started("a", 5)], ["m1(card:a)"]],
    ["a thread it starts before its words", [started("a", 0), said("m1", 9)], ["m1(card:a)=card:a"]],
    [
      "several, and what it told another",
      [started("a", 0), said("m1", 9), started("b", 12), told("r1", 13)],
      ["m1(card:a card:b r1)=card:a"],
    ],
    [
      "steps between them do not part them",
      [said("m1", 0), step("s1", 2), started("a", 5)],
      ["m1(card:a)", "s1"],
    ],
    [
      "steps after a thread stand over it, so the words come right above it",
      [step("s1", 0), started("a", 1), step("s2", 3), said("m1", 9)],
      ["s1+s2", "m1(card:a)=card:a"],
    ],
    ["steps after a thread without any before it", [started("a", 1), step("s1", 3)], ["s1", "[card:a]"]],
    [
      "the first of two messages has it",
      [started("a", 0), said("m1", 9), said("m2", 10)],
      ["m1(card:a)=card:a", "m2"],
    ],
    ["words of yours part them", [started("a", 0), yours("y1", 3), said("m1", 9)], ["[card:a]", "y1", "m1"]],
    [
      "words of a thread part them",
      [said("m1", 0), report("t1", 3), started("a", 5)],
      ["m1", "t1", "[card:a]"],
    ],
    ["nobody said anything", [yours("y1", 0), started("a", 5), told("r1", 6)], ["y1", "[card:a r1]"]],
    [
      "a schedule started it",
      [said("m1", 0), started("a", 5, "Every day, 8 AM"), said("m2", 9)],
      ["m1", "[card:a]", "m2"],
    ],
  ])("%s", (_, items, rows) => {
    expect(drawn(items)).toEqual(rows);
  });

  test("only words of the same turn have it: after ten minutes it stands alone", () => {
    const s = NEAR / S;
    expect(drawn([said("m1", 0), started("a", s)])).toEqual(["m1(card:a)"]);
    expect(drawn([said("m1", 0), started("a", s + 1)])).toEqual(["m1", "[card:a]"]);
    expect(drawn([started("a", 0), said("m1", s + 1)])).toEqual(["[card:a]", "m1"]);
    expect(drawn([started("a", 0), started("b", s), said("m1", 2 * s)])).toEqual([
      "m1(card:a card:b)=card:a",
    ]);
  });
});
