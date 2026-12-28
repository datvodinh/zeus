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

// With the panel open, what you had been reading stood 22 to 44 px lower (1.33.1): the lines that came above it had pushed
// it down.
test("what you read keeps its place when lines come or go above it, and the end of a chat stays its end", () => {
  const highs = [300, 100, 120, 90, 200, 80, 260, 40];
  const feed = (dep: number) => (
    <Box dep={dep}>
      <div data-testid="column">
        {highs.map((_, i) => (
          <div key={i} />
        ))}
      </div>
    </Box>
  );
  const { getByTestId, rerender } = render(feed(0));
  const [el, column] = [getByTestId("box"), getByTestId("column")];
  const turns = (now: number[], lines: number, dep: number) => {
    lay(column, now, lines);
    rerender(feed(dep));
  };
  const topOf = (row: number) => (column.children[row] as HTMLElement).offsetTop - el.scrollTop;
  turns(highs, 720, 1);
  expect(el.scrollTop).toBe(el.scrollHeight);
  el.scrollTop = 500;
  el.dispatchEvent(new Event("scroll"));
  expect(topOf(4)).toBe(166);
  const narrow = [388, 122, 164, 112, 266, 102, 326, 40];
  turns(narrow, 440, 2);
  expect(topOf(4)).toBe(166);
  turns(highs, 720, 3);
  expect(topOf(4)).toBe(166);
  expect(el.scrollTop).toBe(500);
  el.scrollTop = el.scrollHeight - 400;
  el.dispatchEvent(new Event("scroll"));
  turns(narrow, 440, 4);
  expect(el.scrollTop).toBe(el.scrollHeight);
});
