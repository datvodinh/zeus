import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { hideToast, toast, useToast } from "./toast.ts";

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
