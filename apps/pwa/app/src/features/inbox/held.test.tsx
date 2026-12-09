import { act, render, renderHook, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { approveWithUndo, held, useHeld } from "./held.ts";

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.runOnlyPendingTimers();
  vi.useRealTimers();
  held.clear();
});

type Toast = NonNullable<ReturnType<typeof useToast>>;

function Probe({ onToast }: { onToast: (t: Toast) => void }) {
  const t = useToast();
  const h = useHeld();
  if (t) onToast(t);
  return (
    <output data-testid="held">
      {[...h.keys()].join(",")}|{t?.text}|{t?.action}
    </output>
  );
}

const shown = () => screen.getByTestId("held").textContent;

test("an approval is held for four seconds, then sent once, and no longer held", async () => {
  const send = vi.fn(() => Promise.resolve());
  render(<Probe onToast={() => {}} />);
  act(() => approveWithUndo(["a1", "a2"], send));
  expect(shown()).toBe("a1,a2|Approved|Undo");
  await act(() => vi.advanceTimersByTimeAsync(3999));
  expect(send).not.toHaveBeenCalled();
  await act(() => vi.advanceTimersByTimeAsync(1));
  expect(send.mock.calls).toEqual([["a1"], ["a2"]]);
  expect(shown().startsWith("|")).toBe(true);
});

test("Undo within the four seconds releases every held approval and nothing is sent", async () => {
  const send = vi.fn(() => Promise.resolve());
  let last: Toast | undefined;
  render(<Probe onToast={(t) => (last = t)} />);
  act(() => approveWithUndo(["a1", "a2"], send, "Approved 2"));
  expect(shown()).toBe("a1,a2|Approved 2|Undo");
  act(() => last?.onAction?.());
  expect(held.size).toBe(0);
  expect(shown()).toContain("|Approved 2|");
  await act(() => vi.advanceTimersByTimeAsync(10_000));
  expect(send).not.toHaveBeenCalled();
});

test("a refused approval toasts the broker's words", async () => {
  const send = vi.fn(() => Promise.reject(new Error("It expired")));
  render(<Probe onToast={() => {}} />);
  act(() => approveWithUndo(["a1"], send));
  await act(() => vi.advanceTimersByTimeAsync(4000));
  expect(shown()).toBe("|It expired|");
});

test("useHeld returns the held map itself", () => {
  const { result } = renderHook(() => useHeld());
  expect(result.current).toBe(held);
});
