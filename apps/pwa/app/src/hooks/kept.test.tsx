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

test("what the broker made of a change takes its place, unless something newer did", async () => {
  const c = wrapper().client.asClient();
  let said = Promise.resolve("first");
  const store = kept(() => said);
  said = Promise.resolve("*.tracker.io");
  await store.change(c, "*.Tracker.io", () => Promise.resolve());
  await waitFor(() => expect(store.now(c)).toBe("*.tracker.io"));

  const late: { say?: (now: string) => void } = {};
  said = new Promise((say) => {
    late.say = say;
  });
  await store.change(c, "two", () => Promise.resolve());
  store.put(c, "three");
  late.say?.("2");
  await said;
  await Promise.resolve();
  expect(store.now(c)).toBe("three");
});

test("an answer that was on its way when a change was made does not undo it", async () => {
  const c = wrapper().client.asClient();
  const at = { broker: "old" };
  const late: { say?: (now: string) => void } = {};
  const answers = [
    new Promise<string>((say) => {
      late.say = say;
    }),
  ];
  const store = kept(() => answers.shift() ?? Promise.resolve(at.broker));
  const asked = store.read(c);
  const saved = store.change(c, "new", () => {
    at.broker = "new, as the broker writes it";
    return Promise.resolve();
  });
  late.say?.("old");
  await asked;
  expect(store.now(c)).toBe("new");
  await saved;
  await waitFor(() => expect(store.now(c)).toBe("new, as the broker writes it"));
});

test("changes go one after another, so the last one made is the last one kept", async () => {
  const c = wrapper().client.asClient();
  const at = { broker: "" };
  const store = kept(() => Promise.resolve(at.broker));
  const goes: (() => void)[] = [];
  const send = (to: string) => () =>
    new Promise<void>((done) => {
      goes.push(() => {
        at.broker = to;
        done();
      });
    });
  const first = store.change(c, "one", send("one"));
  const second = store.change(c, "two", send("two"));
  await waitFor(() => expect(goes).toHaveLength(1));
  goes[0]?.();
  await first;
  expect(store.now(c)).toBe("two");
  await waitFor(() => expect(goes).toHaveLength(2));
  goes[1]?.();
  await second;
  expect([store.now(c), at.broker]).toEqual(["two", "two"]);
});

test("one client's value is not another's", () => {
  const a = wrapper().client.asClient();
  const b = wrapper().client.asClient();
  const store = kept(() => Promise.resolve(""));
  store.put(a, "mine");
  expect([store.now(a), store.now(b)]).toEqual(["mine", undefined]);
});
