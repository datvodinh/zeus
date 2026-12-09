import { act, renderHook, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, test, vi } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { wrapper } from "../test/render.tsx";
import { chatView, threadVm } from "../test/vm.ts";
import { useClient, useConnection, useLoad, useView } from "./useClient.ts";

afterEach(() => {
  vi.useRealTimers();
});

test("useClient outside the client context refuses with an error", () => {
  vi.spyOn(console, "error").mockImplementation(() => {});
  expect(() => renderHook(() => useClient())).toThrow("no client");
});

describe("useView", () => {
  test("watches its streams while mounted and releases them on unmount", () => {
    const { client, Wrap } = wrapper();
    const { unmount } = renderHook(() => useView(["chat:p1", "fleet"], () => 0), { wrapper: Wrap });
    expect([...client.watched.keys()]).toEqual(["chat:p1", "fleet"]);
    unmount();
    expect(client.watched.size).toBe(0);
  });

  test("changing the streams releases the old ones and watches the new", () => {
    const { client, Wrap } = wrapper();
    const { rerender } = renderHook(({ s }) => useView(s, () => 0), {
      wrapper: Wrap,
      initialProps: { s: ["chat:p1"] },
    });
    rerender({ s: ["chat:p2"] });
    expect([...client.watched.keys()]).toEqual(["chat:p2"]);
  });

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

  test("a change on a stream it does not read causes no render", () => {
    vi.useFakeTimers();
    const { client, Wrap } = wrapper();
    const read = vi.fn(() => 0);
    renderHook(() => useView(["chat:p1"], read), { wrapper: Wrap });
    const before = read.mock.calls.length;
    act(() => {
      client.emit("inbox");
      vi.advanceTimersToNextFrame();
    });
    expect(read.mock.calls.length).toBe(before);
  });

  test("a change that arrives right before unmount is dropped without a render", () => {
    vi.useFakeTimers();
    const { client, Wrap } = wrapper();
    const read = vi.fn(() => 0);
    const { unmount } = renderHook(() => useView(["chat:p1"], read), { wrapper: Wrap });
    client.emit("chat:p1");
    unmount();
    const before = read.mock.calls.length;
    vi.advanceTimersToNextFrame();
    client.emit("chat:p1");
    vi.advanceTimersToNextFrame();
    expect(read.mock.calls.length).toBe(before);
  });
});

describe("useLoad", () => {
  test("has no data until the request answers, then the result and no error", async () => {
    const { Wrap } = wrapper();
    const { result } = renderHook(() => useLoad(() => Promise.resolve("ready"), []), { wrapper: Wrap });
    expect(result.current.data).toBeUndefined();
    await waitFor(() => expect(result.current.data).toBe("ready"));
    expect(result.current.error).toBe("");
  });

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

  test("an answer after unmount is ignored", async () => {
    const { Wrap } = wrapper();
    const answers: ((v: string) => void)[] = [];
    const load = () => new Promise<string>((r) => answers.push(r));
    const { result, unmount } = renderHook(() => useLoad(load, []), { wrapper: Wrap });
    unmount();
    answers[0]?.("late");
    await Promise.resolve();
    expect(result.current.data).toBeUndefined();
  });

  test("the loader is given the client", async () => {
    const { client, Wrap } = wrapper({
      client: new FakeClient().on("projectList", () => ({
        case: "projects",
        value: { projects: [{ id: "p9" }] },
      })),
    });
    const { result } = renderHook(() => useLoad((c) => c.call("projectList", {}, "projects"), []), {
      wrapper: Wrap,
    });
    await waitFor(() => expect(result.current.data?.projects[0]?.id).toBe("p9"));
    expect(client.sentOf("projectList")).toHaveLength(1);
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
