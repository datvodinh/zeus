import { act, renderHook } from "@testing-library/react";
import { expect, test } from "vitest";
import { mapStore, put, useStore } from "./store.ts";

test("readers follow a store, and an entry comes and goes without changing what was read before", () => {
  const s = mapStore<string>();
  const before = s.get();
  const { result, unmount } = renderHook(() => useStore(s).get("a"));
  act(() => put(s, "a", "one"));
  expect(result.current).toBe("one");
  act(() => put(s, "a", undefined));
  expect(result.current).toBeUndefined();
  expect(before.size).toBe(0);
  unmount();
  put(s, "a", "two");
  expect([result.current, s.get().get("a")]).toEqual([undefined, "two"]);
});
