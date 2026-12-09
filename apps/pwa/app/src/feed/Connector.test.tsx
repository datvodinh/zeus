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

test.each([
  [{ state: "working" } as const, "working", false],
  [{ state: "needs_you" } as const, "now", true],
  [{ state: "done", updatedMs: 1700000000000 } as const, clock(1700000000000), false],
  [{ state: "review_ready", updatedMs: 1700000000000 } as const, clock(1700000000000), false],
  [{ state: "failed" } as const, "failed", false],
  [{ state: "paused" } as const, "paused", false],
])("a thread line for %j reads %j", (over, meta, asking) => {
  render(<ThreadLine t={threadVm({ title: "Fix currency", ...over })} />);
  const b = screen.getByTestId("thread-chip");
  expect(b.querySelector("span")?.textContent).toBe(meta);
  expect(b.classList.contains("asking")).toBe(asking);
});
