import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { lookOf } from "../components/thread/ThreadIcon.tsx";
import { clock } from "../lib/format.ts";
import { threadVm } from "../test/vm.ts";
import { ThreadPill } from "./ThreadPill.tsx";

const at = 1700000000000;

test.each([
  [{ state: "working", active: true } as const, "Working", "working", true],
  [{ state: "working", active: true, planNow: 2, planTotal: 5 } as const, "Step 2 of 5", "working", true],
  [{ state: "working", active: false } as const, "Working", "working", false],
  [{ state: "queued" as never }, "Starting", "working", false],
  [{ state: "working", rested: true, updatedMs: at } as const, `Done · ${clock(at)}`, "done", false],
  [{ state: "needs_you" } as const, "Needs you", "needs", false],
  [{ state: "done", rested: true, updatedMs: at } as const, `Done · ${clock(at)}`, "done", false],
  [{ state: "review_ready", rested: true, updatedMs: at } as const, `Done · ${clock(at)}`, "done", false],
  [{ state: "failed" } as const, "Failed", "failed", false],
  [{ state: "paused" } as const, "Paused", "idle", false],
])("a thread's pill for %j reads %j with the %s icon", (over, words, look, live) => {
  const t = threadVm({ title: "Fix currency", ...over });
  render(<ThreadPill t={t} />);
  const pill = screen.getByTestId("thread-chip");
  expect(pill.querySelector(".tpill-state")?.textContent).toBe(words);
  expect(pill.querySelector(".tpill-state")?.classList.contains("strong")).toBe(look === "needs");
  expect(lookOf(t)).toBe(look);
  const icon = pill.querySelector(".tic");
  expect(icon?.getAttribute("data-look")).toBe(look);
  expect(icon?.classList.contains("live")).toBe(live);
});

test("a thread this place does not know has the idle icon", () => {
  expect(lookOf(undefined)).toBe("idle");
});
