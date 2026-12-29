import { render } from "@testing-library/react";
import type { ReactNode } from "react";
import { expect, test } from "vitest";
import { useStickToBottom } from "./useStickToBottom.ts";

// jsdom lays nothing out: the test gives the box its heights.
function size(el: HTMLElement, scrollHeight: number, clientHeight = 100) {
  Object.defineProperty(el, "scrollHeight", { value: scrollHeight, configurable: true });
  Object.defineProperty(el, "clientHeight", { value: clientHeight, configurable: true });
}

function Box({ dep, children }: { dep: number; children?: ReactNode }) {
  const ref = useStickToBottom(dep);
  return (
    <div ref={ref} data-testid="box">
      {children}
    </div>
  );
}

const set = (el: Element, name: string, value: number) =>
  Object.defineProperty(el, name, { value, configurable: true });

/** The rows of a feed one under the other, for lines of this width. */
function lay(column: HTMLElement, highs: number[], lines: number) {
  column.style.setProperty("--col", `${lines}px`);
  let top = 0;
  for (const [i, row] of Array.from(column.children).entries()) {
    set(row, "offsetTop", top);
    set(row, "offsetHeight", highs[i] ?? 0);
    top += (highs[i] ?? 0) + 14;
  }
  set(column, "offsetHeight", top - 14);
  size(column.parentElement as HTMLElement, top - 14, 400);
}

test("stays put once the reader has scrolled up more than 80 px, and follows again when back near the bottom", () => {
  const { getByTestId, rerender } = render(<Box dep={0} />);
  const el = getByTestId("box");
  size(el, 500);
  el.scrollTop = 200;
  el.dispatchEvent(new Event("scroll"));
  size(el, 900);
  rerender(<Box dep={1} />);
  expect(el.scrollTop).toBe(200);
  el.scrollTop = 730;
  el.dispatchEvent(new Event("scroll"));
  size(el, 1200);
  rerender(<Box dep={2} />);
  expect(el.scrollTop).toBe(1200);
});

// The page's own scroll is told a frame later. With the keyboard open by then, it looked as if you had left the end.
test("follows on when the page gets longer before it is told of its own scroll", () => {
  const { getByTestId, rerender } = render(<Box dep={0} />);
  const el = getByTestId("box");
  size(el, 500);
  rerender(<Box dep={1} />);
  size(el, 740);
  el.dispatchEvent(new Event("scroll"));
  rerender(<Box dep={2} />);
  expect(el.scrollTop).toBe(740);
});

// With the panel open, what you had been reading stood 22 to 44 px lower (1.33.1): the lines that came above it had pushed
// it down.
const wide = { highs: [300, 100, 120, 90, 200, 80, 260, 40], lines: 720 };
const narrow = { highs: [388, 122, 164, 112, 266, 102, 326, 40], lines: 440 };

/** A chat with these rows on a page of 400 px. */
function chat() {
  let dep = 0;
  const feed = () => (
    <Box dep={dep}>
      <div data-testid="column">
        {wide.highs.map((_, i) => (
          <div key={i} />
        ))}
      </div>
    </Box>
  );
  const { getByTestId, rerender } = render(feed());
  const [el, column] = [getByTestId("box"), getByTestId("column")];
  const scrolls = (to: number) => {
    el.scrollTop = to;
    el.dispatchEvent(new Event("scroll"));
  };
  const turns = ({ highs, lines }: typeof wide, itself?: number) => {
    lay(column, highs, lines);
    if (itself !== undefined) scrolls(itself);
    dep++;
    rerender(feed());
  };
  turns(wide);
  const topOf = (row: number) => (column.children[row] as HTMLElement).offsetTop - el.scrollTop;
  return { el, scrolls, turns, topOf };
}

test("what you read keeps its place when lines come or go above it, and the end of a chat stays its end", () => {
  const { el, scrolls, turns, topOf } = chat();
  expect(el.scrollTop).toBe(el.scrollHeight);
  scrolls(500);
  expect(topOf(4)).toBe(166);
  turns(narrow);
  expect(topOf(4)).toBe(166);
  turns(wide);
  expect(topOf(4)).toBe(166);
  expect(el.scrollTop).toBe(500);
  scrolls(el.scrollHeight - 400);
  turns(narrow);
  expect(el.scrollTop).toBe(el.scrollHeight);
});

// A browser scrolls before it tells of the new heights: to hold what it takes for the first line, and off a page that got
// shorter. Taken for your own scroll, that moved the words by up to 176 px, or took you to the end of the chat.
test("a browser that scrolls by itself when the lines break anew takes nothing from its place", () => {
  const { el, scrolls, turns, topOf } = chat();
  scrolls(500);
  turns(narrow, 676);
  expect(topOf(4)).toBe(166);
  turns(wide, el.scrollHeight - 400);
  expect(topOf(4)).toBe(166);
  expect(el.scrollTop).toBe(500);
});

test("a page that comes near the end of its chat goes there in the same movement", () => {
  const { el, scrolls, turns } = chat();
  turns(narrow);
  scrolls(el.scrollHeight - 400 - 110);
  turns(wide);
  expect(el.scrollTop).toBe(el.scrollHeight);
});
