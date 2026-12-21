import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { hideToast, takeToastAction, toast, useToast } from "./toast.ts";

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
});

test("hideToast takes the toast away at once", () => {
  const { result } = renderHook(() => useToast());
  act(() => toast("Deleted", "Undo", () => {}));
  act(() => hideToast());
  expect(result.current).toBeNull();
});

test("the toast's action can be taken once while it shows, and not after it has gone", () => {
  const undo = vi.fn();
  const { result } = renderHook(() => useToast());
  act(() => toast("Resolved", "Undo", undo));
  let took = false;
  act(() => {
    took = takeToastAction();
  });
  expect(took).toBe(true);
  expect(undo).toHaveBeenCalledTimes(1);
  expect(result.current).toBeNull();
  expect(takeToastAction()).toBe(false);
  act(() => toast("Resolved", "Undo", undo));
  vi.advanceTimersByTime(5001);
  expect(takeToastAction()).toBe(false);
  act(() => toast("Copied"));
  expect(takeToastAction()).toBe(false);
  expect(undo).toHaveBeenCalledTimes(1);
});
