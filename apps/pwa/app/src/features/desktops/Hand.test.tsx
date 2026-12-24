import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { Hand } from "./Hand.tsx";

beforeEach(() => {
  vi.useFakeTimers();
  vi.spyOn(Element.prototype, "getBoundingClientRect").mockReturnValue({ width: 400 } as DOMRect);
});

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

function show() {
  const on = { move: vi.fn(), click: vi.fn(), right: vi.fn(), scroll: vi.fn() };
  render(
    <Hand
      size={{ width: 1280, height: 800 }}
      at={{ x: 640, y: 400 }}
      onMove={on.move}
      onClick={on.click}
      onRightClick={on.right}
      onScroll={on.scroll}
    />,
  );
  const pad = screen.getByTestId("trackpad");
  const finger = (pointerId: number) => ({
    down: (clientX: number, clientY: number) => fireEvent.pointerDown(pad, { pointerId, clientX, clientY }),
    move: (clientX: number, clientY: number) => fireEvent.pointerMove(pad, { pointerId, clientX, clientY }),
    up: (clientX: number, clientY: number) => fireEvent.pointerUp(pad, { pointerId, clientX, clientY }),
    lost: () => fireEvent.pointerCancel(pad, { pointerId }),
  });
  return { on, one: finger(1), two: finger(2) };
}

test("a tap clicks where the pointer is, even when the finger slips a little", () => {
  const { on, one } = show();
  one.down(100, 100);
  one.move(103, 102);
  one.up(103, 102);
  expect(on.click).toHaveBeenCalledTimes(1);
  expect(on.move).not.toHaveBeenCalled();
});

test("a drag moves the pointer by how far the finger went, faster than it, and stops at the edge", () => {
  const { on, one } = show();
  one.down(100, 100);
  one.move(110, 100);
  expect(on.move).toHaveBeenLastCalledWith({ x: 691, y: 400 }, false);
  one.move(390, 100);
  one.up(390, 100);
  expect(on.move).toHaveBeenLastCalledWith({ x: 1280, y: 400 }, true);
  expect(on.click).not.toHaveBeenCalled();
});

test("a finger that rests is a right click, and lifting it is not a click too", () => {
  const { on, one } = show();
  one.down(100, 100);
  vi.advanceTimersByTime(500);
  one.up(100, 100);
  expect(on.right).toHaveBeenCalledTimes(1);
  expect(on.click).not.toHaveBeenCalled();
});

test("two fingers scroll, and the last one to lift neither clicks nor moves", () => {
  const { on, one, two } = show();
  one.down(100, 300);
  two.down(200, 300);
  one.move(100, 270);
  two.move(200, 270);
  expect(on.scroll.mock.calls.flat().reduce((a: number, b: number) => a + b, 0)).toBe(2);
  one.up(100, 270);
  two.up(200, 270);
  vi.advanceTimersByTime(1000);
  expect([on.click, on.right, on.move].map((f) => f.mock.calls.length)).toEqual([0, 0, 0]);
});

test("a touch the system takes away does nothing", () => {
  const { on, one } = show();
  one.down(100, 100);
  one.lost();
  vi.advanceTimersByTime(1000);
  expect([on.click, on.right, on.move].map((f) => f.mock.calls.length)).toEqual([0, 0, 0]);
});
