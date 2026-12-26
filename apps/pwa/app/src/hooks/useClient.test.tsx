import { act, renderHook, waitFor } from "@testing-library/react";
import { useEffect, useState } from "react";
import { afterEach, describe, expect, test, vi } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { wrapper } from "../test/render.tsx";
import { chatView, threadVm } from "../test/vm.ts";
import { useConnection, useLoad, useView } from "./useClient.ts";

afterEach(() => {
  vi.useRealTimers();
});

describe("useView", () => {
  test("reads the view again when one of its streams changes, once per frame for a burst", () => {
    vi.useFakeTimers();
    const { client, Wrap } = wrapper();
    const read = vi.fn((c: ReturnType<FakeClient["asClient"]>) => c.core.chat("p1").threads.length);
    const { result } = renderHook(() => useView(["chat:p1"], read), { wrapper: Wrap });
    expect(result.current).toBe(0);
    const before = read.mock.calls.length;
    client.chats.set("p1", chatView({ threads: [threadVm()] }));
    act(() => {
      for (let i = 0; i < 50; i++) client.emit("chat:p1");
      vi.advanceTimersToNextFrame();
    });
    expect(result.current).toBe(1);
    expect(read.mock.calls.length - before).toBeLessThanOrEqual(2);
  });

  test("an effect sees a change that came just before a render that changed nothing else", () => {
    vi.useFakeTimers();
    const { client, Wrap } = wrapper();
    const seen: number[] = [];
    const { result } = renderHook(
      () => {
        const threads = useView(["chat:p1"], (c) => c.core.chat("p1").threads.length);
        const [, setOther] = useState(0);
        useEffect(() => {
          seen.push(threads);
        }, [threads]);
        return setOther;
      },
      { wrapper: Wrap },
    );
    act(() => result.current(1));
    client.chats.set("p1", chatView({ threads: [threadVm()] }));
    act(() => {
      client.emit("chat:p1");
      result.current(1);
    });
    act(() => {
      vi.advanceTimersToNextFrame();
    });
    expect(seen).toEqual([0, 1]);
  });
});

describe("useLoad", () => {
  test("a refused request shows its message and keeps the data it had", async () => {
    const { Wrap } = wrapper();
    let fail = false;
    const load = () => (fail ? Promise.reject(new Error("No such project")) : Promise.resolve("first"));
    const { result } = renderHook(() => useLoad(load, []), { wrapper: Wrap });
    await waitFor(() => expect(result.current.data).toBe("first"));
    fail = true;
    act(() => result.current.reload());
    await waitFor(() => expect(result.current.error).toBe("No such project"));
    expect(result.current.data).toBe("first");
  });

  test("reload asks again and a success clears the earlier error", async () => {
    const { Wrap } = wrapper();
    const load = vi.fn<() => Promise<string>>().mockRejectedValueOnce(new Error("offline"));
    load.mockResolvedValue("back");
    const { result } = renderHook(() => useLoad(load, []), { wrapper: Wrap });
    await waitFor(() => expect(result.current.error).toBe("offline"));
    act(() => result.current.reload());
    await waitFor(() => expect(result.current.data).toBe("back"));
    expect(result.current.error).toBe("");
    expect(load).toHaveBeenCalledTimes(2);
  });

  test("a page opened again starts with the last answer kept under its name", async () => {
    const { Wrap } = wrapper();
    const later = vi.fn(() => new Promise<string>(() => {}));
    const first = renderHook(() => useLoad(() => Promise.resolve("known"), [], "files"), { wrapper: Wrap });
    await waitFor(() => expect(first.result.current.loaded).toBe(true));
    first.unmount();
    const again = renderHook(() => useLoad(later, [], "files"), { wrapper: Wrap });
    expect([again.result.current.data, again.result.current.loaded]).toEqual(["known", false]);
    const other = renderHook(() => useLoad(later, [], "machines"), { wrapper: Wrap });
    expect(other.result.current.data).toBeUndefined();
  });

  test("a changed dependency loads again, and the slower answer of the old one is dropped", async () => {
    const { Wrap } = wrapper();
    const answers = new Map<string, (v: string) => void>();
    const load = (key: string) => () => new Promise<string>((r) => answers.set(key, r));
    const { result, rerender } = renderHook(({ k }) => useLoad(load(k), [k]), {
      wrapper: Wrap,
      initialProps: { k: "a" },
    });
    rerender({ k: "b" });
    await act(async () => {
      answers.get("b")?.("for b");
      await Promise.resolve();
    });
    expect(result.current.data).toBe("for b");
    await act(async () => {
      answers.get("a")?.("for a");
      await Promise.resolve();
    });
    expect(result.current.data).toBe("for b");
  });
});

test("useConnection follows the client's connection", () => {
  const { client, Wrap } = wrapper();
  const { result } = renderHook(() => useConnection(), { wrapper: Wrap });
  expect(result.current).toBe("open");
  act(() => client.setConnection("offline"));
  expect(result.current).toBe("offline");
  act(() => client.setConnection("signed_out"));
  expect(result.current).toBe("signed_out");
});
