import { act, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { holdQuote, type Quote, useQuote } from "../../lib/quotes.ts";
import { useToast } from "../../lib/toast.ts";
import { changedFile } from "../../test/gitKit.ts";
import { DiffLines } from "./DiffLines.tsx";

function Held({ thread }: { thread: string }) {
  const q = useQuote(thread);
  return <output data-testid="quote">{q ? JSON.stringify(q) : ""}</output>;
}
function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

const copied = vi.fn<(text: string) => Promise<void>>(() => Promise.resolve());

beforeEach(() => {
  copied.mockClear();
  vi.stubGlobal("navigator", { clipboard: { writeText: copied } });
});
afterEach(() => {
  holdQuote("t1", null);
  vi.useRealTimers();
  Reflect.deleteProperty(document, "elementFromPoint");
});

function show(props: Partial<Parameters<typeof DiffLines>[0]> = {}) {
  render(
    <>
      <DiffLines file={changedFile()} thread="t1" {...props} />
      <Held thread="t1" />
      <Toasts />
    </>,
  );
}
const rows = () => screen.getAllByTestId("diff-line");
const texts = () =>
  rows().map(
    (r) =>
      `${r.querySelector(".no")?.textContent}|${r.querySelector(".sg")?.textContent}|${r.querySelector(".tx")?.textContent}`,
  );

/** jsdom lays nothing out: the pointer is over whichever element the test names. */
function pointAt(el: Element | null | undefined) {
  document.elementFromPoint = () => el ?? null;
}
const lineNo = (i: number) => rows()[i]?.querySelector(".no");

/** Holds lines from..to with the mouse on their numbers, as a drag down the gutter. */
function drag(from: number, to: number) {
  const well = screen.getByTestId("diff");
  pointAt(lineNo(from));
  fireEvent.pointerDown(lineNo(from) as Element, { pointerType: "mouse", button: 0 });
  pointAt(lineNo(to));
  fireEvent.pointerMove(well, { pointerType: "mouse" });
  fireEvent.pointerUp(well, { pointerType: "mouse" });
}
const quote = () => JSON.parse(screen.getByTestId("quote").textContent || "null") as Quote | null;

test("unified: every line with its number and sign, removed lines numbered as before the change", () => {
  show();
  expect(screen.getByTestId("diff").querySelector(".hunk")?.textContent).toBe("@@ fn main");
  expect(texts()).toEqual(["1||keep", "2|−|old one", "3|−|old two", "2|+|new one", "3||tail"]);
});

test("split: removed lines sit against added ones, the extra one against an empty cell", () => {
  show({ split: true });
  const pairs = [...screen.getByTestId("diff").querySelectorAll(".gpair")].map((p) =>
    [...p.children].map((c) => (c.classList.contains("empty") ? null : c.querySelector(".tx")?.textContent)),
  );
  expect(pairs).toEqual([
    ["keep", "keep"],
    ["old one", "new one"],
    ["old two", null],
    ["tail", "tail"],
  ]);
});

test.each([
  ["a binary file", { binary: true }, "Binary file"],
  ["a file too large to show", { truncated: true }, "Too large to show"],
  ["a rename without changed lines", {}, "No changed lines"],
])("%s has no lines and says so", (_, over, want) => {
  show({ file: changedFile({ patch: "", ...over }) });
  expect(screen.getByTestId("diff").textContent).toBe(want);
  expect(screen.queryAllByTestId("diff-line")).toHaveLength(0);
});

test("a patch that was cut shows its lines and says the rest is missing", () => {
  show({ file: changedFile({ truncated: true }) });
  expect(rows()).toHaveLength(5);
  expect(screen.getByTestId("diff").textContent).toContain("The rest is too large to show");
});

test("lines of a patch that is not a patch at all are left out, without a crash", () => {
  show({ file: changedFile({ patch: "\\ No newline at end of file\ngarbage\n@@ broken @@" }) });
  expect(screen.getByTestId("diff").textContent).toBe("No changed lines");
});

test("dragging over line numbers holds those lines and offers to ask the thread or copy", () => {
  show();
  drag(1, 3);
  expect(rows().map((r) => r.classList.contains("held"))).toEqual([false, true, true, true, false]);
  expect(screen.getByRole("menu")).toBeTruthy();
  expect(screen.getAllByRole("menuitem").map((b) => b.textContent)).toEqual(["Ask the Thread", "Copy"]);
});

test("asking the thread hands it the lines as they are after the change and opens the thread", async () => {
  show();
  drag(1, 3);
  await userEvent.click(screen.getByTestId("ask-thread"));
  expect(quote()).toEqual({
    path: "src/app/main.ts",
    side: "new",
    startLine: 2,
    endLine: 2,
    text: "new one",
  });
  expect(location.pathname).toBe("/t/t1");
  expect(screen.queryByTestId("ask-menu")).toBeNull();
});

test("only removed lines held are quoted from the old side", async () => {
  show();
  drag(2, 1);
  await userEvent.click(screen.getByTestId("ask-thread"));
  expect(quote()).toEqual({
    path: "src/app/main.ts",
    side: "old",
    startLine: 2,
    endLine: 3,
    text: "old one\nold two",
  });
});

test("copy puts the held lines' text on the clipboard and says so", async () => {
  show();
  drag(0, 1);
  await userEvent.click(screen.getByTestId("copy-lines"));
  expect(copied).toHaveBeenCalledWith("keep\nold one");
  expect((await screen.findByText("Copied")).dataset.testid).toBe("toast");
  expect(screen.queryByTestId("ask-menu")).toBeNull();
});

test("with no thread to ask, only copy is offered", () => {
  show({ thread: undefined });
  drag(0, 0);
  expect(screen.getAllByRole("menuitem").map((b) => b.textContent)).toEqual(["Copy"]);
});

test("Escape or a press elsewhere lets the lines go; a press on the menu does not", () => {
  show();
  drag(0, 0);
  fireEvent.pointerDown(screen.getByTestId("copy-lines"));
  expect(screen.getByTestId("ask-menu")).toBeTruthy();
  fireEvent.keyDown(window, { key: "a" });
  expect(screen.getByTestId("ask-menu")).toBeTruthy();
  fireEvent.keyDown(window, { key: "Escape" });
  expect(screen.queryByTestId("ask-menu")).toBeNull();
  drag(0, 0);
  fireEvent.pointerDown(document.body);
  expect(screen.queryByTestId("ask-menu")).toBeNull();
  expect(rows().some((r) => r.classList.contains("held"))).toBe(false);
});

test("a mouse press on a line's text, or with another button, holds nothing", () => {
  show();
  const text = rows()[0]?.querySelector(".tx");
  pointAt(text);
  fireEvent.pointerDown(text as Element, { pointerType: "mouse", button: 0 });
  fireEvent.pointerUp(screen.getByTestId("diff"));
  pointAt(lineNo(0));
  fireEvent.pointerDown(lineNo(0) as Element, { pointerType: "mouse", button: 2 });
  fireEvent.pointerUp(screen.getByTestId("diff"));
  expect(screen.queryByTestId("ask-menu")).toBeNull();
});

test("a finger holds a line after 400 ms; lifting or moving sooner is a scroll, not a hold", () => {
  vi.useFakeTimers();
  show();
  const well = screen.getByTestId("diff");
  const row = rows()[4] as Element;
  pointAt(row);
  fireEvent.pointerDown(row, { pointerType: "touch" });
  act(() => void vi.advanceTimersByTime(399));
  fireEvent.pointerMove(well, { pointerType: "touch" });
  act(() => void vi.advanceTimersByTime(1000));
  fireEvent.pointerUp(well, { pointerType: "touch" });
  expect(screen.queryByTestId("ask-menu")).toBeNull();

  fireEvent.pointerDown(row, { pointerType: "touch" });
  fireEvent.pointerUp(well, { pointerType: "touch" });
  act(() => void vi.advanceTimersByTime(1000));
  expect(screen.queryByTestId("ask-menu")).toBeNull();

  fireEvent.pointerDown(row, { pointerType: "touch" });
  act(() => void vi.advanceTimersByTime(400));
  expect(rows()[4]?.classList.contains("held")).toBe(true);
  fireEvent.pointerUp(well, { pointerType: "touch" });
  expect(screen.getByTestId("ask-menu")).toBeTruthy();
});
