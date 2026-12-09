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

test("with nothing stored the mode is System and the accent the default, drawn dark on a dark system", async () => {
  const m = await load();
  m.startAppearance();
  const { result } = renderHook(() => m.useAppearance());
  expect(result.current).toEqual({ mode: "system", accent: "default" });
  expect(root().dataset.theme).toBe("dark");
  expect(root().dataset.accent).toBe("default");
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

test("a stored choice is read at load, and a value that is not a choice falls back", async () => {
  localStorage.setItem("appearance", "light");
  localStorage.setItem("accent", "mint");
  let m = await load();
  m.startAppearance();
  expect(root().dataset.theme).toBe("light");
  expect(root().dataset.accent).toBe("mint");
  localStorage.setItem("appearance", "neon");
  localStorage.setItem("accent", "<script>");
  m = await load();
  m.startAppearance();
  expect(root().dataset.theme).toBe("dark");
  expect(root().dataset.accent).toBe("default");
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

test("a change cross-fades: the fading class is on for 220 ms", async () => {
  vi.useFakeTimers();
  const m = await load();
  m.setAppearance({ mode: "light" });
  expect(root().classList.contains("fading")).toBe(true);
  vi.advanceTimersByTime(219);
  expect(root().classList.contains("fading")).toBe(true);
  vi.advanceTimersByTime(1);
  expect(root().classList.contains("fading")).toBe(false);
});

test("when storage refuses, the choice still applies for this visit", async () => {
  const m = await load();
  vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
    throw new Error("denied");
  });
  expect(() => m.setAppearance({ mode: "light" })).not.toThrow();
  expect(root().dataset.theme).toBe("light");
});

test("when storage cannot be read at load, the defaults are used", async () => {
  vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
    throw new Error("denied");
  });
  const m = await load();
  m.startAppearance();
  expect(root().dataset.theme).toBe("dark");
  expect(root().dataset.accent).toBe("default");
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

test("the browser's own chrome gets the page color", async () => {
  const meta = document.createElement("meta");
  meta.name = "theme-color";
  document.head.append(meta);
  root().style.setProperty("--bg", " #101010 ");
  const m = await load();
  m.startAppearance();
  expect(meta.getAttribute("content")).toBe("#101010");
  meta.remove();
  root().style.removeProperty("--bg");
});
