import { act, renderHook } from "@testing-library/react";
import { describe, expect, test, vi } from "vitest";
import { match, navigate, pageUnderSettings, usePath } from "./router.ts";

describe("match", () => {
  test.each([
    ["/p/:project/threads", "/p/abc/threads", { project: "abc" }],
    ["/p/:project/threads", "/p/abc/threads/", { project: "abc" }],
    ["/", "/", {}],
    ["/t/:id", "/t/a%20b", { id: "a b" }],
    ["/:a/:b", "/x/y", { a: "x", b: "y" }],
  ])("%s matches %s", (pattern, path, want) => {
    expect(match(pattern, path)).toEqual(want);
  });

  test.each([
    ["/p/:project/threads", "/p/abc"],
    ["/p/:project/threads", "/p/abc/files"],
    ["/p/:project", "/p/abc/threads"],
    ["/p/:project", "/"],
    ["/", "/p"],
  ])("%s does not match %s", (pattern, path) => {
    expect(match(pattern, path)).toBeNull();
  });
});

describe("navigate", () => {
  test("pushes a history entry and usePath follows it", () => {
    const before = history.length;
    const { result } = renderHook(() => usePath());
    expect(result.current).toBe("/");
    act(() => navigate("/p/abc"));
    expect(result.current).toBe("/p/abc");
    expect(history.length).toBe(before + 1);
  });

  test("replace changes the address without a new history entry", () => {
    navigate("/first");
    const before = history.length;
    navigate("/second?x=1", true);
    expect(location.pathname + location.search).toBe("/second?x=1");
    expect(history.length).toBe(before);
  });

  test("going to the address already shown adds nothing", () => {
    navigate("/same?q=1");
    const before = history.length;
    navigate("/same?q=1");
    expect(history.length).toBe(before);
  });

  test("the browser's back button is followed too", () => {
    const { result } = renderHook(() => usePath());
    act(() => navigate("/one"));
    act(() => {
      history.replaceState(null, "", "/elsewhere");
      window.dispatchEvent(new PopStateEvent("popstate"));
    });
    expect(result.current).toBe("/elsewhere");
  });

  test("an unmounted reader is no longer told", () => {
    const { result, unmount } = renderHook(() => usePath());
    unmount();
    navigate("/later");
    expect(result.current).toBe("/");
  });
});

describe("motion", () => {
  test("a push and a pop go through a view transition, marked for the slide; tab to tab has none", () => {
    const start = vi.fn((update: () => void) => update());
    Object.defineProperty(document, "startViewTransition", { value: start, configurable: true });
    navigate("/inbox");
    navigate("/");
    expect(start).not.toHaveBeenCalled();
    navigate("/p/abc");
    expect(start).toHaveBeenCalledTimes(1);
    expect(document.documentElement.dataset.nav).toBe("push");
    navigate("/");
    expect(document.documentElement.dataset.nav).toBe("pop");
    Reflect.deleteProperty(document, "startViewTransition");
  });
});

describe("the page's own Back", () => {
  test("reads as going back wherever the address leads", () => {
    const start = vi.fn((update: () => void) => update());
    Object.defineProperty(document, "startViewTransition", { value: start, configurable: true });
    navigate("/t/thread-1");
    expect(document.documentElement.dataset.nav).toBe("push");
    navigate("/p/abc", false, true);
    expect(document.documentElement.dataset.nav).toBe("pop");
    Reflect.deleteProperty(document, "startViewTransition");
  });
});

function withMove(moving: boolean) {
  const skipTransition = vi.fn();
  const updates: (() => void)[] = [];
  const start = vi.fn((f: () => void) => {
    updates.push(f);
    return { skipTransition };
  });
  Object.defineProperty(document, "startViewTransition", { value: start, configurable: true });
  const el = document.createElement("div");
  if (moving) el.setAttribute("data-moving", "in");
  document.body.append(el);
  return {
    skipTransition,
    run: () => {
      for (const f of updates) f();
    },
    done: () => el.remove(),
  };
}

describe("a window that moves its own layout", () => {
  test("is left to it: the browser's own move is skipped", async () => {
    const m = withMove(true);
    navigate("/t/thread-2");
    m.run();
    await Promise.resolve();
    expect(m.skipTransition).toHaveBeenCalledTimes(1);
    m.done();
    Reflect.deleteProperty(document, "startViewTransition");
  });

  test("any other page keeps the browser's move", async () => {
    const m = withMove(false);
    navigate("/t/thread-3");
    m.run();
    await Promise.resolve();
    expect(m.skipTransition).not.toHaveBeenCalled();
    m.done();
    Reflect.deleteProperty(document, "startViewTransition");
  });
});

describe("the page under Settings", () => {
  test("is the last page that is not Settings, whatever Settings page is open", () => {
    navigate("/machines/m1");
    navigate("/settings");
    navigate("/settings/usage");
    expect(pageUnderSettings()).toBe("/machines/m1");
    navigate("/inbox", true);
    expect(pageUnderSettings()).toBe("");
  });

  test("is nothing when Settings was opened by its address", () => {
    history.replaceState(null, "", "/settings");
    expect(pageUnderSettings()).toBe("");
  });
});
