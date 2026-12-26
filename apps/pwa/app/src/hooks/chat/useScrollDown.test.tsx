import { fireEvent, render, screen } from "@testing-library/react";
import { useRef } from "react";
import { expect, test, vi } from "vitest";
import { isAway, useScrollDown } from "./useScrollDown.ts";

test("the button shows once the reader is more than 60% of a screen above the end", () => {
  expect(isAway({ scrollHeight: 2000, clientHeight: 800, scrollTop: 1200 })).toBe(false);
  expect(isAway({ scrollHeight: 2000, clientHeight: 800, scrollTop: 719 })).toBe(true);
  expect(isAway({ scrollHeight: 2000, clientHeight: 800, scrollTop: 720 })).toBe(false);
});

function Feed() {
  const ref = useRef<HTMLDivElement>(null);
  const { away, down } = useScrollDown(ref);
  return (
    <>
      <div ref={ref} data-testid="feed" />
      <button type="button" data-away={away} onClick={down}>
        down
      </button>
    </>
  );
}

test("one click goes all the way down, to the end as it is when it gets there", () => {
  vi.useFakeTimers();
  render(<Feed />);
  const el = screen.getByTestId("feed");
  Object.defineProperty(el, "clientHeight", { value: 800, configurable: true });
  Object.defineProperty(el, "scrollHeight", { value: 2000, configurable: true });
  el.scrollTop = 100;
  fireEvent.scroll(el);
  const b = screen.getByText("down");
  expect(b.dataset.away).toBe("true");
  fireEvent.click(b);
  vi.advanceTimersByTime(100);
  expect(el.scrollTop).toBeGreaterThan(100);
  expect(el.scrollTop).toBeLessThan(1200);
  Object.defineProperty(el, "scrollHeight", { value: 2600, configurable: true });
  vi.advanceTimersByTime(1500);
  expect(el.scrollTop).toBe(1800);
  fireEvent.scroll(el);
  expect(b.dataset.away).toBe("false");
  vi.useRealTimers();
});
