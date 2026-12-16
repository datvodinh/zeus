import type { Item } from "@app/client";
import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { clock } from "../../lib/format.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { chatView, threadView, threadVm } from "../../test/vm.ts";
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

test("the capsule shows the title and which of the project's threads it is, by creation order", () => {
  const c = new FakeClient();
  const t = threadVm({ id: "t2", title: "Second", createdMs: 20 });
  c.chats.set(
    "p1",
    chatView({ threads: [threadVm({ id: "t3", createdMs: 30 }), t, threadVm({ id: "t1", createdMs: 10 })] }),
  );
  renderScreen(<ThreadBar tv={threadView({ thread: t })} back="/p/p1" menu={menu} />, { client: c });
  expect(screen.getByTestId("thread-capsule").textContent).toBe("Second2/3");
});

test("a project's only thread shows no count", () => {
  const c = new FakeClient();
  const t = threadVm({ title: "Only" });
  c.chats.set("p1", chatView({ threads: [t] }));
  renderScreen(<ThreadBar tv={threadView({ thread: t })} back="/p/p1" menu={menu} />, { client: c });
  expect(screen.getByTestId("thread-capsule").textContent).toBe("Only");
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
  expect(status.querySelector(".i") !== null).toBe(word === "Done");
});

test("before the thread is known there is a back button but no status, menu or count", async () => {
  renderScreen(<ThreadBar tv={threadView()} back="/p/p9" menu={menu} />);
  expect(screen.queryByTestId("thread-status")).toBeNull();
  expect(screen.queryByTestId("thread-more")).toBeNull();
  expect(screen.getByTestId("title").textContent).toBe("");
  await userEvent.click(screen.getByRole("button", { name: "Back" }));
  expect(location.pathname).toBe("/p/p9");
});

test("the menu lists the items given and runs the one picked", async () => {
  const user = userEvent.setup();
  const onClick = vi.fn();
  const items = [{ label: "Resolve", onClick, testId: "resolve" }];
  renderScreen(<ThreadBar tv={threadView({ thread: threadVm() })} back="/" menu={items} />);
  expect(screen.queryByRole("menu")).toBeNull();
  await user.click(screen.getByTestId("thread-more"));
  await user.click(screen.getByRole("menuitem", { name: "Resolve" }));
  expect(onClick).toHaveBeenCalledOnce();
  expect(screen.queryByRole("menu")).toBeNull();
});

test("in the pane the menu and the threads button sit on the line above, once", () => {
  renderScreen(<ThreadBar tv={threadView({ thread: threadVm() })} back="/" menu={menu} />, {
    place: "pane",
    wide: true,
  });
  expect(screen.getAllByTestId("thread-more")).toHaveLength(1);
  expect(screen.getByTestId("thread-more").closest(".ptbar")).not.toBeNull();
  expect(screen.getByTestId("open-threads").closest(".ptbar")).not.toBeNull();
});

test("outside the pane there is no threads button on the thread's bar", () => {
  renderScreen(<ThreadBar tv={threadView({ thread: threadVm() })} back="/" menu={menu} />);
  expect(screen.queryByTestId("open-threads")).toBeNull();
  expect(screen.getByTestId("thread-more").closest(".thbar")).not.toBeNull();
});

test("a thread that works in a terminal has no strip, whatever it ran", () => {
  renderScreen(<ScreenStrip tv={threadView()} face={<i />} onOpen={() => {}} />);
  expect(screen.queryByTestId("screen-strip")).toBeNull();
  cleanup();
  const tv = threadView({ thread: threadVm({ needsKind: "code", state: "working" }), items: [tool()] });
  renderScreen(<ScreenStrip tv={tv} face={<i />} onOpen={() => {}} />);
  expect(screen.queryByTestId("screen-strip")).toBeNull();
});

test("a screen's strip names the computer and its caption, and opens big", async () => {
  const onOpen = vi.fn();
  const tv = threadView({
    screen: { run: "r1", live: true, driving: "agent", caption: "Opening Safari" },
    runs: [run("Laptop"), run("Studio")],
  });
  renderScreen(<ScreenStrip tv={tv} face={<i data-testid="face" />} onOpen={onOpen} />);
  const strip = screen.getByTestId("screen-strip");
  expect(strip.querySelector("b")?.textContent).toBe("Screen · Studio");
  expect(strip.querySelector("small")?.textContent).toBe("Opening Safari");
  expect(screen.getByTestId("face")).toBeTruthy();
  await userEvent.click(screen.getByRole("button", { name: "Open the Screen" }));
  expect(onOpen).toHaveBeenCalledOnce();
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

test("a computer thread that ended without a screen has no strip", () => {
  const t = threadVm({ needsKind: "computer", state: "failed" });
  renderScreen(<ScreenStrip tv={threadView({ thread: t })} face={<i />} onOpen={() => {}} />);
  expect(screen.queryByTestId("screen-strip")).toBeNull();
});
