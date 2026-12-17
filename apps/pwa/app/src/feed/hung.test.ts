import { describe, expect, test } from "vitest";
import { item, messageItem } from "../test/feedItems.ts";
import { threadVm } from "../test/vm.ts";
import { hungLines } from "./hung.ts";

const card = (id: string) => ({ ...item("thread", { thread: threadVm({ id }) }), id: `card:${id}` });

describe("which thread lines hang under the coordinator's bubble", () => {
  test("a thread whose question has its line is no row here", () => {
    const rows = [messageItem({ text: "Two threads." }), card("a"), card("b")];
    expect([...hungLines(rows, new Set(["a"]))]).toEqual(["card:b"]);
  });
});
