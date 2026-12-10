import { act, fireEvent, render, screen } from "@testing-library/react";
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

test("one click goes all the way down, to the end as it is when the smooth scroll settles", () => {
  vi.useFakeTimers();
  render(<Feed />);
  const el = screen.getByTestId("feed");
  Object.defineProperty(el, "clientHeight", { value: 800, configurable: true });
  Object.defineProperty(el, "scrollHeight", { value: 2000, configurable: true });
  const to = vi.fn();
  el.scrollTo = to;
  el.scrollTop = 100;
  fireEvent.scroll(el);
  const b = screen.getByText("down");
  expect(b.dataset.away).toBe("true");
  fireEvent.click(b);
  expect(to).toHaveBeenCalledWith({ top: 2000, behavior: "smooth" });
  // More arrived while it scrolled: the settle still lands on the end.
  Object.defineProperty(el, "scrollHeight", { value: 2600, configurable: true });
  act(() => {
    vi.advanceTimersByTime(450);
  });
  expect(el.scrollTop).toBe(2600);
  expect(b.dataset.away).toBe("false");
  vi.useRealTimers();
});
