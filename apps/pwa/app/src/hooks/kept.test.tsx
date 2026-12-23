import { act, renderHook, waitFor } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { wrapper } from "../test/render.tsx";
import { kept } from "./kept.ts";

test("two screens read one value: the last one known shows at once, then what was loaded", async () => {
  const { Wrap } = wrapper();
  let n = 0;
  const store = kept(() => Promise.resolve(++n));
  const first = renderHook(() => store.useNow(), { wrapper: Wrap });
  expect(first.result.current).toBeUndefined();
  await waitFor(() => expect(first.result.current).toBe(1));
  const second = renderHook(() => store.useNow(), { wrapper: Wrap });
  expect(second.result.current).toBe(1);
  await waitFor(() => expect(second.result.current).toBe(2));
  expect(first.result.current).toBe(2);
});

test("a change shows before it is saved, and goes back when it is refused", async () => {
  const { client, Wrap } = wrapper();
  const c = client.asClient();
  const store = kept(() => Promise.resolve("old"));
  const { result } = renderHook(() => store.useNow(), { wrapper: Wrap });
  await waitFor(() => expect(result.current).toBe("old"));
  const gate: { refuse?: (e: Error) => void } = {};
  const pending = new Promise<void>((_, reject) => {
    gate.refuse = reject;
  });
  const send = vi.fn(() => pending);
  let saved: Promise<void> = Promise.resolve();
  act(() => {
    saved = store.change(c, "new", send);
  });
  expect(result.current).toBe("new");
  gate.refuse?.(new Error("no"));
  await act(() => expect(saved).rejects.toThrow("no"));
  expect(result.current).toBe("old");
});

test("one client's value is not another's", () => {
  const a = wrapper().client.asClient();
  const b = wrapper().client.asClient();
  const store = kept(() => Promise.resolve(""));
  store.put(a, "mine");
  expect([store.now(a), store.now(b)]).toEqual(["mine", undefined]);
});
