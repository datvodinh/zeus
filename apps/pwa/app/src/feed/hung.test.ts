import { describe, expect, test } from "vitest";
import { agentItem, item, messageItem, toolItem } from "../test/feedItems.ts";
import { threadVm } from "../test/vm.ts";
import { hungLines } from "./hung.ts";

const none = new Set<string>();
const card = (id: string) => ({ ...item("thread", { thread: threadVm({ id }) }), id: `card:${id}` });

describe("which thread lines hang under the coordinator's bubble", () => {
  test("the line right under the coordinator's message", () => {
    expect([...hungLines([messageItem({ text: "On it." }), card("a")], none)]).toEqual(["card:a"]);
  });

  test("every line of a run started together", () => {
    const rows = [messageItem({ text: "Two threads." }), card("a"), card("b")];
    expect([...hungLines(rows, none)]).toEqual(["card:a", "card:b"]);
  });

  test("rows the chat does not draw do not come between", () => {
    const rows = [messageItem({ text: "On it." }), item("thought", { text: "hm" }), toolItem(), card("a")];
    expect([...hungLines(rows, none)]).toEqual(["card:a"]);
  });

  test("a thread whose question has its line is no row here", () => {
    const rows = [messageItem({ text: "Two threads." }), card("a"), card("b")];
    expect([...hungLines(rows, new Set(["a"]))]).toEqual(["card:b"]);
  });

  test("not under your message, a thread's post or a line that stands alone", () => {
    expect(hungLines([messageItem({ author: "human", text: "go" }), card("a")], none).size).toBe(0);
    expect(hungLines([messageItem({ author: "thread", text: "done" }), card("a")], none).size).toBe(0);
    expect(hungLines([card("a")], none).size).toBe(0);
    expect(hungLines([messageItem({ text: "On it." }), agentItem("later"), card("a")], none).size).toBe(0);
  });
});
