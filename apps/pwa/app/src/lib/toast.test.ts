import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { hideToast, toast, useToast } from "./toast.ts";

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
});

test("a toast with an action shows it and goes away after five seconds", () => {
  const undo = vi.fn();
  const { result } = renderHook(() => useToast());
  expect(result.current).toBeNull();
  act(() => toast("Archived", "Undo", undo));
  expect(result.current?.text).toBe("Archived");
  expect(result.current?.action).toBe("Undo");
  result.current?.onAction?.();
  expect(undo).toHaveBeenCalledOnce();
  act(() => void vi.advanceTimersByTime(4999));
  expect(result.current).not.toBeNull();
  act(() => void vi.advanceTimersByTime(1));
  expect(result.current).toBeNull();
});

test("a toast without an action goes away after four seconds", () => {
  const { result } = renderHook(() => useToast());
  act(() => toast("Saved"));
  act(() => void vi.advanceTimersByTime(3999));
  expect(result.current?.text).toBe("Saved");
  act(() => void vi.advanceTimersByTime(1));
  expect(result.current).toBeNull();
});

test("hideToast takes the toast away at once", () => {
  const { result } = renderHook(() => useToast());
  act(() => toast("Deleted", "Undo", () => {}));
  act(() => hideToast());
  expect(result.current).toBeNull();
});

test("a second toast replaces the first and restarts the four seconds", () => {
  const { result } = renderHook(() => useToast());
  act(() => toast("One"));
  const first = result.current?.id;
  act(() => void vi.advanceTimersByTime(3000));
  act(() => toast("Two"));
  expect(result.current?.text).toBe("Two");
  expect(result.current?.id).not.toBe(first);
  act(() => void vi.advanceTimersByTime(3000));
  expect(result.current?.text).toBe("Two");
  act(() => void vi.advanceTimersByTime(1000));
  expect(result.current).toBeNull();
});

test("a toast sent with nothing listening, or after unmount, is dropped", () => {
  toast("Nobody home");
  const { result, unmount } = renderHook(() => useToast());
  expect(result.current).toBeNull();
  unmount();
  toast("Gone");
  expect(result.current).toBeNull();
});
