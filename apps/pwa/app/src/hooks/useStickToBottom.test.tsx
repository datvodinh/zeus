import { render } from "@testing-library/react";
import { expect, test } from "vitest";
import { useStickToBottom } from "./useStickToBottom.ts";

// jsdom lays nothing out: the test gives the box its heights.
function size(el: HTMLElement, scrollHeight: number, clientHeight = 100) {
  Object.defineProperty(el, "scrollHeight", { value: scrollHeight, configurable: true });
  Object.defineProperty(el, "clientHeight", { value: clientHeight, configurable: true });
}

function Box({ dep }: { dep: number }) {
  const ref = useStickToBottom(dep);
  return <div ref={ref} data-testid="box" />;
}

test("follows new content to the bottom while the reader is at the bottom", () => {
  const { getByTestId, rerender } = render(<Box dep={0} />);
  const el = getByTestId("box");
  size(el, 500);
  rerender(<Box dep={1} />);
  expect(el.scrollTop).toBe(500);
});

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

test("a render with the same content does not move the reader", () => {
  const { getByTestId, rerender } = render(<Box dep={0} />);
  const el = getByTestId("box");
  size(el, 500);
  rerender(<Box dep={0} />);
  expect(el.scrollTop).toBe(0);
});
