import { fireEvent, render, screen } from "@testing-library/react";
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

test("lines of a patch that is not a patch at all are left out, without a crash", () => {
  show({ file: changedFile({ patch: "\\ No newline at end of file\ngarbage\n@@ broken @@" }) });
  expect(screen.getByTestId("diff").textContent).toBe("No changed lines");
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
