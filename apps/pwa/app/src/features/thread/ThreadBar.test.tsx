import type { Item } from "@app/client";
import { cleanup, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { clock } from "../../lib/format.ts";
import { renderScreen } from "../../test/render.tsx";
import { threadView, threadVm } from "../../test/vm.ts";
import { ScreenStrip, ThreadBar } from "./ThreadBar.tsx";

const menu = [{ label: "Details", onClick: vi.fn(), testId: "toggle-details" }];

const tool = (over: Partial<Extract<Item, { type: "tool" }>> = {}): Item => ({
  type: "tool",
  id: "x1",
  tsMs: 0,
  status: "completed",
  category: "",
  title: "Bash",
  native: "Bash",
  input: '{"command":"npm test"}',
  output: "ok",
  exitCode: 0,
  content: [],
  ...over,
});

const run = (machineName: string) => ({
  id: `r-${machineName}`,
  machine: "m1",
  machineName,
  state: "running",
  harness: "claude-code",
  model: "",
  startedMs: 0,
  endedMs: 0,
});

test.each([
  ["needs_you", "Needs you"],
  ["failed", "Failed"],
  ["paused", "Paused"],
] as const)("a %s thread's status line says %s and when it last moved", (state, word) => {
  const t = threadVm({ state, updatedMs: 1_700_000_000_000 });
  renderScreen(<ThreadBar tv={threadView({ thread: t })} back="/" menu={menu} />);
  expect(screen.getByTestId("thread-status").textContent).toBe(`${word} · ${clock(1_700_000_000_000)}`);
});

test.each([
  [{ state: "working", active: true, rested: false }, "Working"],
  [{ state: "working", active: false, rested: true }, "Done"],
  [{ state: "review_ready", rested: true }, "Done"],
  [{ state: "done", rested: true }, "Done"],
] as const)("a thread %j says %s: at rest it is Done wherever it is named", (over, word) => {
  const t = threadVm({ ...over, updatedMs: 1_700_000_000_000 });
  renderScreen(<ThreadBar tv={threadView({ thread: t })} back="/" menu={menu} />);
  const status = screen.getByTestId("thread-status");
  expect(status.textContent).toBe(`${word} · ${clock(1_700_000_000_000)}`);
  expect(status.querySelector(".tic")?.getAttribute("data-look")).toBe(word === "Done" ? "done" : "working");
});

test("on the desk the header is one row: Back, the title over its status, the menu and the threads button", () => {
  const t = threadVm({ title: "Fix currency", state: "needs_you", updatedMs: 1_700_000_000_000 });
  renderScreen(<ThreadBar tv={threadView({ thread: t })} back="/" menu={menu} />, {
    place: "pane",
    wide: true,
  });
  const row = screen.getByTestId("thread-status").closest(".tbar");
  expect(row).not.toBeNull();
  for (const id of ["title", "thread-more", "open-threads"])
    expect(screen.getAllByTestId(id).map((el) => el.closest(".tbar"))).toEqual([row]);
  expect(screen.getByRole("button", { name: "Back" }).closest(".tbar")).toBe(row);
  expect(screen.getByTestId("thread-status").textContent).toBe(`Needs you · ${clock(1_700_000_000_000)}`);
  expect(document.querySelector(".thbar")).toBeNull();
});

test("a screen without a caption has no second line: a terminal command is never the screen's step", () => {
  const tv = threadView({
    screen: { run: "r1", live: false, driving: "agent", caption: "" },
    items: [tool()],
  });
  renderScreen(<ScreenStrip tv={tv} face={<i />} onOpen={() => {}} />);
  expect(screen.getByTestId("screen-strip").textContent).toBe("Screen");
});

test("a working computer thread keeps its strip from the first moment: waiting for a computer, then starting the screen", () => {
  const t = threadVm({ needsKind: "computer", state: "working" });
  renderScreen(<ScreenStrip tv={threadView({ thread: t })} face={<i />} onOpen={() => {}} />);
  expect(screen.getByTestId("screen-strip").textContent).toBe("Waiting for a computer");
  expect(screen.getByRole("button", { name: "Open the Screen" })).toHaveProperty("disabled", true);
  cleanup();
  renderScreen(
    <ScreenStrip tv={threadView({ thread: t, runs: [run("Studio")] })} face={<i />} onOpen={() => {}} />,
  );
  expect(screen.getByTestId("screen-strip").textContent).toBe("Screen · StudioStarting the screen");
});
