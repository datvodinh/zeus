import { act, renderHook, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, test, vi } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { project, wrapper } from "../test/render.tsx";
import { chatView, threadVm } from "../test/vm.ts";
import { setWindowWidth } from "../test/window.ts";
import { useAuth } from "./useAuth.ts";
import { useBackups } from "./useBackups.ts";
import { useNow } from "./useNow.ts";
import { usePlace } from "./usePlace.ts";
import { usePress } from "./usePress.ts";
import { useAllThreads, useProjects, useWorkingThreads } from "./useProjects.ts";
import { useWide, useWideWindow } from "./useWide.ts";

afterEach(() => {
  vi.useRealTimers();
});

describe("useNow", () => {
  test("gives the time now and moves on at each tick", () => {
    vi.useFakeTimers({ now: 1000 });
    const { result } = renderHook(() => useNow(5000));
    expect(result.current).toBe(1000);
    act(() => void vi.advanceTimersByTime(4999));
    expect(result.current).toBe(1000);
    act(() => void vi.advanceTimersByTime(1));
    expect(result.current).toBe(6000);
  });

  test("stops ticking once unmounted", () => {
    vi.useFakeTimers();
    const { unmount } = renderHook(() => useNow(1000));
    unmount();
    expect(vi.getTimerCount()).toBe(0);
  });
});

describe("usePress", () => {
  test("a count found when the page opens does nothing", () => {
    const act_ = vi.fn();
    renderHook(() => usePress(3, act_));
    expect(act_).not.toHaveBeenCalled();
  });

  test("each rise of the count runs the latest action once", () => {
    const first = vi.fn();
    const second = vi.fn();
    const { rerender } = renderHook(({ n, f }) => usePress(n, f), { initialProps: { n: 0, f: first } });
    rerender({ n: 1, f: first });
    expect(first).toHaveBeenCalledOnce();
    rerender({ n: 1, f: first });
    expect(first).toHaveBeenCalledOnce();
    rerender({ n: 2, f: second });
    expect(second).toHaveBeenCalledOnce();
    expect(first).toHaveBeenCalledOnce();
  });

  test("a count reset to zero runs nothing", () => {
    const f = vi.fn();
    const { rerender } = renderHook(({ n }) => usePress(n, f), { initialProps: { n: 2 } });
    rerender({ n: 0 });
    expect(f).not.toHaveBeenCalled();
  });
});

describe("useWide", () => {
  test("the window is wide from 700 and follows a resize", () => {
    const { result } = renderHook(() => useWideWindow());
    expect(result.current).toBe(false);
    act(() => setWindowWidth(700));
    expect(result.current).toBe(true);
    act(() => setWindowWidth(699));
    expect(result.current).toBe(false);
  });

  test.each([
    ["main", true, true],
    ["pane", true, false],
    ["embedded", true, false],
    ["main", false, false],
  ] as const)("a page placed in %s of a wide=%s window lays out wide=%s", (place, wide, want) => {
    const { Wrap } = wrapper({ place, wide });
    const { result } = renderHook(() => ({ wide: useWide(), place: usePlace() }), { wrapper: Wrap });
    expect(result.current.wide).toBe(want);
    expect(result.current.place).toBe(place);
  });

  test("outside any place a page is in the main column", () => {
    const { result } = renderHook(() => usePlace());
    expect(result.current).toBe("main");
  });
});

describe("useProjects", () => {
  test("outside the shell there are no projects and reload is harmless", () => {
    const { result } = renderHook(() => useProjects());
    expect(result.current.projects).toEqual([]);
    expect(() => result.current.reload()).not.toThrow();
  });

  test("every thread of every project is read from the project chats, which are watched", () => {
    const client = new FakeClient();
    client.chats.set(
      "p1",
      chatView({ threads: [threadVm({ id: "a" }), threadVm({ id: "b", state: "done" })] }),
    );
    client.chats.set("p2", chatView({ project: "p2", threads: [threadVm({ id: "c", project: "p2" })] }));
    const { Wrap } = wrapper({ client, projects: [project(), project({ id: "p2", name: "Two" })] });
    const { result } = renderHook(() => ({ all: useAllThreads(), working: useWorkingThreads() }), {
      wrapper: Wrap,
    });
    expect(result.current.all.map((t) => t.id)).toEqual(["a", "b", "c"]);
    expect(result.current.working.map((t) => t.id)).toEqual(["a", "c"]);
    expect([...client.watched.keys()]).toEqual(["chat:p1", "chat:p2"]);
  });

  test("with no projects there are no threads", () => {
    const { Wrap } = wrapper({ projects: [] });
    const { result } = renderHook(() => useAllThreads(), { wrapper: Wrap });
    expect(result.current).toEqual([]);
  });
});

test("useAuth outside the shell is a signed-out owner with email sign-in only", async () => {
  const { result } = renderHook(() => useAuth());
  expect(result.current.auth.signedIn).toBe(false);
  expect(result.current.auth.providers).toEqual({ email: true, github: false, apple: false });
  await expect(result.current.refresh()).resolves.toBeUndefined();
});

describe("useBackups", () => {
  test("is not loaded and off until the list answers", () => {
    const { Wrap } = wrapper({ client: new FakeClient().on("backupList", () => new Promise(() => {})) });
    const { result } = renderHook(() => useBackups(), { wrapper: Wrap });
    expect(result.current).toMatchObject({ on: false, loaded: false, backups: [] });
  });

  test("backup is on when a key is set, with each project's backup", async () => {
    const client = new FakeClient().on("backupList", () => ({
      case: "backups",
      value: { publicKey: "a2V5", backups: [{ project: "p1" }] },
    }));
    const { Wrap } = wrapper({ client });
    const { result } = renderHook(() => useBackups(), { wrapper: Wrap });
    await waitFor(() => expect(result.current.loaded).toBe(true));
    expect(result.current.on).toBe(true);
    expect(result.current.backups.map((b) => b.project)).toEqual(["p1"]);
    act(() => result.current.reload());
    await waitFor(() => expect(client.sentOf("backupList")).toHaveLength(2));
  });

  test("with no key set it is loaded and off", async () => {
    const client = new FakeClient().on("backupList", () => ({ case: "backups", value: {} }));
    const { Wrap } = wrapper({ client });
    const { result } = renderHook(() => useBackups(), { wrapper: Wrap });
    await waitFor(() => expect(result.current.loaded).toBe(true));
    expect(result.current.on).toBe(false);
  });
});
