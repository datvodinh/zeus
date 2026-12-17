import { renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { usePaneMove } from "./paneMove.ts";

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
