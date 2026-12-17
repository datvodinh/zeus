import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { clock } from "../lib/format.ts";
import { threadVm } from "../test/vm.ts";
import { ThreadLine } from "./Connector.tsx";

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
