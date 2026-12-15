import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { paneMoveMs, usePaneMove } from "./paneMove.ts";

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
});

const move = (path: string, open: boolean) =>
  renderHook(({ p, o }: { p: string; o: boolean }) => usePaneMove(p, o), {
    initialProps: { p: path, o: open },
  });

test("a window that opens with its pane, or without one, does not move", () => {
  expect(move("/t/a", true).result.current).toEqual({});
  expect(move("/p/x", false).result.current).toEqual({});
});

test("the pane slides in as it opens, then rests", () => {
  const h = move("/p/x", false);
  h.rerender({ p: "/t/a", o: true });
  expect(h.result.current).toEqual({ moving: "in" });
  act(() => void vi.advanceTimersByTime(paneMoveMs));
  expect(h.result.current).toEqual({});
});

test("the pane that closed is kept, by its address, until it has slid out", () => {
  const h = move("/t/a", true);
  h.rerender({ p: "/p/x", o: false });
  expect(h.result.current).toEqual({ moving: "out", from: "/t/a" });
  act(() => void vi.advanceTimersByTime(paneMoveMs));
  expect(h.result.current).toEqual({});
});

test("one pane giving way to another is no move", () => {
  const h = move("/t/a", true);
  h.rerender({ p: "/t/b", o: true });
  expect(h.result.current).toEqual({});
});

test("opened again while it slides out, the new pane slides in", () => {
  const h = move("/t/a", true);
  h.rerender({ p: "/p/x", o: false });
  h.rerender({ p: "/t/b", o: true });
  expect(h.result.current).toEqual({ moving: "in" });
});
