import { renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { usePaneMove } from "./paneMove.ts";

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
});

type At = { p: string; o: boolean; at?: string };
const move = (path: string, open: boolean) => {
  const initialProps: At = { p: path, o: open };
  return renderHook(({ p, o, at = "/" }: At) => usePaneMove(p, at, o), { initialProps });
};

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

test("another place of the app takes over in one way, whatever its pane does, and the next move there is a move again", () => {
  const h = move("/t/a", true);
  h.rerender({ p: "/machines", o: false, at: "/machines" });
  expect(h.result.current).toEqual({ moving: "turn", from: "/t/a" });
  h.rerender({ p: "/machines/m1", o: true, at: "/machines" });
  expect(h.result.current).toEqual({ moving: "in" });
  h.rerender({ p: "/t/a", o: true });
  expect(h.result.current).toEqual({ moving: "turn", from: "/machines/m1" });
});
