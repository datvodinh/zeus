import { useSyncExternalStore } from "react";

/**
 * Settings > Appearance (design system 57): the mode (the system's, dark or light) and the accent. Both are kept in
 * this browser's localStorage, like nothing else in Settings: they belong to the device, never go to the broker and
 * are never shared between people. index.html applies them before the first paint; this module applies a change.
 */
export const modes = ["system", "dark", "light"] as const;
export const accents = ["default", "mint", "sage", "rose", "sand"] as const;
export type Mode = (typeof modes)[number];
export type Accent = (typeof accents)[number];
export type Appearance = { mode: Mode; accent: Accent };

const read = (key: string): string | null => {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
};

const pick = <T extends string>(all: readonly T[], v: string | null, fallback: T): T =>
  all.find((x) => x === v) ?? fallback;

let current: Appearance = {
  mode: pick(modes, read("appearance"), "system"),
  accent: pick(accents, read("accent"), "default"),
};
const listeners = new Set<() => void>();
const system = typeof matchMedia === "function" ? matchMedia("(prefers-color-scheme: light)") : null;

/** Puts the choice on <html>, and the page color in the browser's own chrome. */
function apply() {
  const root = document.documentElement;
  const light = current.mode === "light" || (current.mode === "system" && system?.matches === true);
  root.dataset.theme = light ? "light" : "dark";
  root.dataset.accent = current.accent;
  const bg = getComputedStyle(root).getPropertyValue("--bg").trim();
  document.querySelector('meta[name="theme-color"]')?.setAttribute("content", bg);
}

/** Called once at start: follows the system while the mode is System, and another tab's change. */
export function startAppearance() {
  apply();
  system?.addEventListener("change", apply);
  addEventListener("storage", (e) => {
    if (e.key !== "appearance" && e.key !== "accent") return;
    current = {
      mode: pick(modes, read("appearance"), "system"),
      accent: pick(accents, read("accent"), "default"),
    };
    apply();
    for (const l of listeners) l();
  });
}

export function setAppearance(patch: Partial<Appearance>) {
  current = { ...current, ...patch };
  try {
    localStorage.setItem("appearance", current.mode);
    localStorage.setItem("accent", current.accent);
  } catch {
    // Private windows may refuse storage: the choice then lasts for this visit.
  }
  // A 0.2 s cross-fade, and nothing moves: only colors change.
  const root = document.documentElement;
  root.classList.add("fading");
  apply();
  setTimeout(() => root.classList.remove("fading"), 220);
  for (const l of listeners) l();
}

export function useAppearance(): Appearance {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => current,
  );
}
