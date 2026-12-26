import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

type Mod = typeof import("./appearance.ts");

let systemLight = false;
let systemListeners: (() => void)[] = [];

// The module reads storage and the system's scheme when it loads, so each test loads a fresh copy.
async function load(): Promise<Mod> {
  vi.resetModules();
  systemListeners = [];
  vi.stubGlobal("matchMedia", (query: string) => ({
    media: query,
    get matches() {
      return query.includes("light") && systemLight;
    },
    addEventListener: (_: string, f: () => void) => systemListeners.push(f),
    removeEventListener: () => {},
  }));
  return import("./appearance.ts");
}

const root = () => document.documentElement;

beforeEach(() => {
  systemLight = false;
  delete root().dataset.theme;
  delete root().dataset.accent;
  root().className = "";
});
afterEach(() => {
  vi.useRealTimers();
});

test("System follows the system: light when it is light, and again when it changes", async () => {
  systemLight = true;
  const m = await load();
  m.startAppearance();
  expect(root().dataset.theme).toBe("light");
  systemLight = false;
  for (const f of systemListeners) f();
  expect(root().dataset.theme).toBe("dark");
});

test("a chosen mode wins over the system, is stored, and readers are told", async () => {
  systemLight = true;
  const m = await load();
  m.startAppearance();
  const { result } = renderHook(() => m.useAppearance());
  act(() => m.setAppearance({ mode: "dark" }));
  expect(result.current).toEqual({ mode: "dark", accent: "default" });
  expect(root().dataset.theme).toBe("dark");
  expect(localStorage.getItem("appearance")).toBe("dark");
  act(() => m.setAppearance({ accent: "rose" }));
  expect(result.current).toEqual({ mode: "dark", accent: "rose" });
  expect(localStorage.getItem("accent")).toBe("rose");
  expect(root().dataset.accent).toBe("rose");
});

test("another look opens as a circle from where it was pressed, the same look and a color at once", async () => {
  const moved = vi.fn((change: () => void) => {
    change();
    return { finished: Promise.resolve() };
  });
  Object.defineProperty(document, "startViewTransition", { value: moved, configurable: true });
  const m = await load();
  m.startAppearance();
  m.setAppearance({ mode: "dark" }, { x: 5, y: 6 });
  m.setAppearance({ accent: "mint" });
  expect(moved).not.toHaveBeenCalled();
  m.setAppearance({ mode: "light" }, { x: 30, y: 40 });
  expect(moved).toHaveBeenCalledOnce();
  expect(root().style.getPropertyValue("--rx")).toBe("30px");
  expect(root().dataset.theme).toBe("light");
  await vi.waitFor(() => expect("ripple" in root().dataset).toBe(false));
  Reflect.deleteProperty(document, "startViewTransition");
});

test("another tab's change is applied and readers are told; an unrelated key is ignored", async () => {
  const m = await load();
  m.startAppearance();
  const { result } = renderHook(() => m.useAppearance());
  localStorage.setItem("appearance", "light");
  localStorage.setItem("accent", "sand");
  act(() => {
    window.dispatchEvent(new StorageEvent("storage", { key: "other" }));
  });
  expect(result.current.mode).toBe("system");
  act(() => {
    window.dispatchEvent(new StorageEvent("storage", { key: "appearance" }));
  });
  expect(result.current).toEqual({ mode: "light", accent: "sand" });
  expect(root().dataset.theme).toBe("light");
});
