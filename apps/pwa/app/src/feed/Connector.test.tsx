import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { clock } from "../lib/format.ts";
import { threadVm } from "../test/vm.ts";
import { Connector, ThreadLine } from "./Connector.tsx";

test("names the thread and its time, and a click opens the thread", async () => {
  render(<Connector thread="t1" title="Fix currency" meta="9:41" />);
  const b = screen.getByRole("button", { name: "Fix currency, 9:41" });
  expect(b.className).toBe("connector");
  expect(b.querySelector("b")?.textContent).toBe("Fix currency");
  await userEvent.click(b);
  expect(location.pathname).toBe("/t/t1");
});

test("while it asks it says so, to readers too", () => {
  render(<Connector thread="t1" title="Fix currency" meta="now" asking />);
  const b = screen.getByRole("button", { name: "Fix currency, needs you" });
  expect(b.className).toBe("connector asking");
  expect(b.querySelector("b")?.textContent).toBe("Fix currency asks");
});

test("with no thread a click goes nowhere", async () => {
  render(<Connector thread="" title="Thread" meta="" />);
  await userEvent.click(screen.getByTestId("connector"));
  expect(location.pathname).toBe("/");
});

const at = 1700000000000;

test.each([
  [{ state: "working", active: true } as const, "working", false],
  [{ state: "working", rested: true, updatedMs: at } as const, `Done · ${clock(at)}`, false],
  [{ state: "needs_you" } as const, "now", true],
  [{ state: "done", rested: true, updatedMs: at } as const, `Done · ${clock(at)}`, false],
  [{ state: "review_ready", rested: true, updatedMs: at } as const, `Done · ${clock(at)}`, false],
  [{ state: "failed" } as const, "failed", false],
  [{ state: "paused" } as const, "paused", false],
])("a thread line for %j reads %j", (over, meta, asking) => {
  render(<ThreadLine t={threadVm({ title: "Fix currency", ...over })} />);
  const b = screen.getByTestId("thread-chip");
  expect(b.querySelector("span")?.textContent).toBe(meta);
  expect(b.classList.contains("asking")).toBe(asking);
  expect(b.classList.contains("hung")).toBe(false);
});

test("hung under the coordinator's bubble, a thread at rest leads with a check and ends on Done and the time", () => {
  render(<ThreadLine t={threadVm({ title: "Fix currency", rested: true, updatedMs: at })} hung />);
  const b = screen.getByTestId("thread-chip");
  expect(b.classList.contains("hung")).toBe(true);
  expect(b.querySelector(".ccurve path")?.getAttribute("d")).toBe("M1 0 V3 a10 10 0 0 0 10 10 h10");
  expect(b.querySelector(":scope > .i")).not.toBeNull();
  expect(b.querySelector(":scope > span:last-child")?.textContent).toBe(`Done · ${clock(at)}`);
  expect(b.getAttribute("aria-label")).toBe(`Fix currency, Done · ${clock(at)}`);
});

test("hung, a thread in a turn leads with the live dot and ends on the three dots", () => {
  render(<ThreadLine t={threadVm({ title: "Fix currency", state: "working", active: true })} hung />);
  const b = screen.getByTestId("thread-chip");
  expect(b.querySelector(".sworking")).not.toBeNull();
  expect(b.querySelector(".dots")).not.toBeNull();
  expect(b.querySelector(":scope > .i")).toBeNull();
  expect(b.getAttribute("aria-label")).toBe("Fix currency, working");
});

test("hung, a thread that asks keeps its square and its words", () => {
  render(<ThreadLine t={threadVm({ title: "Fix currency", state: "needs_you" })} hung />);
  const b = screen.getByTestId("thread-chip");
  expect(b.className).toBe("connector asking hung");
  expect(b.querySelector(".sneeds")).not.toBeNull();
  expect(b.querySelector(".sworking")).toBeNull();
  expect(b.querySelector("b")?.textContent).toBe("Fix currency asks");
});
