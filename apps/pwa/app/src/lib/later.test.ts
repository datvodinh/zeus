import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { clearLater, keep, later, undo, useLater, useStage } from "./later.ts";
import { hideToast, takeToastAction, useToast } from "./toast.ts";

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  clearLater();
  hideToast();
  vi.useRealTimers();
});

const seen = () => renderHook(() => ({ out: useLater(), stage: useStage("a"), toast: useToast() })).result;

test("what is taken away is gone at once, sent after five seconds, and forgotten ten seconds after", async () => {
  const now = seen();
  const send = vi.fn(() => Promise.resolve());
  act(() => later("a", "Deleted", send));
  expect(now.current.out.has("a")).toBe(true);
  expect(now.current.stage).toBe("waits");
  expect(send).not.toHaveBeenCalled();
  await act(() => vi.advanceTimersByTimeAsync(5000));
  expect(send).toHaveBeenCalledTimes(1);
  expect(now.current.stage).toBe("sent");
  act(() => undo("a"));
  expect(now.current.stage).toBe("sent");
  await act(() => vi.advanceTimersByTimeAsync(10_000));
  expect(now.current.out.has("a")).toBe(false);
});

test("Undo brings it back and sends nothing", async () => {
  const now = seen();
  const send = vi.fn(() => Promise.resolve());
  const back = vi.fn();
  act(() => later("a", "Deleted", send, back));
  expect(now.current.toast).toMatchObject({ text: "Deleted", action: "Undo" });
  act(() => void takeToastAction());
  expect(now.current.stage).toBe("");
  expect(back).toHaveBeenCalledTimes(1);
  await act(() => vi.advanceTimersByTimeAsync(20_000));
  expect(send).not.toHaveBeenCalled();
});

const sent = () => Promise.resolve();

test("Undo shows whose it is, but not when it takes back several", () => {
  const now = seen();
  const look = { hat: "classic", color: "honey", item: "" } as const;
  act(() => later("a", "Allowed", sent, undefined, look));
  expect(now.current.toast?.look).toBe(look);
  act(() => later("b", "Allowed", sent, undefined, look));
  expect(now.current.toast).toMatchObject({ text: "2 allowed", look: undefined });
});

test("several of a kind share one Undo, and it brings back all of them", () => {
  const now = seen();
  act(() => {
    later("a", "Deleted", sent);
    later("b", "Deleted", sent);
    later("c", "Archived", sent);
    later("d", "Deleted", sent);
  });
  expect(now.current.toast?.text).toBe("3 deleted");
  act(() => void takeToastAction());
  expect(["a", "b", "c", "d"].filter((id) => now.current.out.has(id))).toEqual(["c"]);
});

test("a refusal brings it back and says why", async () => {
  const now = seen();
  act(() => later("a", "Deleted", () => Promise.reject(new Error("It is in use"))));
  await act(() => vi.advanceTimersByTimeAsync(5000));
  expect(now.current.out.has("a")).toBe(false);
  expect(now.current.toast?.text).toBe("It is in use");
});

test("with no words nothing is said, and leaving the page sends what still waits", async () => {
  const now = seen();
  const send = vi.fn(sent);
  act(() => later("a", "", send));
  expect(now.current.toast).toBeNull();
  act(() => void window.dispatchEvent(new Event("pagehide")));
  expect(send).toHaveBeenCalledTimes(1);
  await act(() => vi.advanceTimersByTimeAsync(5000));
  expect(send).toHaveBeenCalledTimes(1);
});

test("what you ask for again shows at once, sent or not", async () => {
  const now = seen();
  const send = vi.fn(sent);
  act(() => later("a", "Deleted", send));
  act(() => keep("a"));
  expect(now.current.out.has("a")).toBe(false);
  await act(() => vi.advanceTimersByTimeAsync(5000));
  expect(send).not.toHaveBeenCalled();
  act(() => later("a", "Deleted", send));
  await act(() => vi.advanceTimersByTimeAsync(5000));
  act(() => keep("a"));
  expect(send).toHaveBeenCalledTimes(1);
  expect(now.current.out.has("a")).toBe(false);
});
