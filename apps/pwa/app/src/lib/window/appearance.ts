import { store, useStore } from "../store.ts";
import { ripple, type Spot } from "./ripple.ts";

export const modes = ["system", "light", "dark"] as const;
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

const stored = (): Appearance => ({
  mode: pick(modes, read("appearance"), "system"),
  accent: pick(accents, read("accent"), "default"),
});

const look = store(stored());
const media = (q: string) => (typeof matchMedia === "function" ? matchMedia(q) : null);
const system = media("(prefers-color-scheme: light)");
const desk = media("(min-width: 700px)");

export const isApple = (): boolean => /Mac|iPhone|iPad|iPod/.test(navigator.platform);

export const isDesk = (): boolean => desk?.matches ?? false;

const themeOf = ({ mode }: Appearance) =>
  mode === "light" || (mode === "system" && system?.matches === true) ? "light" : "dark";

function apply() {
  const root = document.documentElement;
  root.dataset.theme = themeOf(look.get());
  root.dataset.accent = look.get().accent;
  root.classList.toggle("apple", isApple());
  root.toggleAttribute("data-desk", isDesk());
  const page = getComputedStyle(root).getPropertyValue("--page").trim();
  document.querySelector('meta[name="theme-color"]')?.setAttribute("content", page);
}

export function startAppearance() {
  apply();
  system?.addEventListener("change", apply);
  desk?.addEventListener("change", apply);
  addEventListener("storage", (e) => {
    if (e.key === "appearance" || e.key === "accent") change(stored());
  });
}

function change(next: Appearance) {
  look.set(next);
  apply();
}

export function setAppearance(patch: Partial<Appearance>, from?: Spot) {
  const next = { ...look.get(), ...patch };
  try {
    localStorage.setItem("appearance", next.mode);
    localStorage.setItem("accent", next.accent);
  } catch {
    console.warn("This browser keeps no settings: the look lasts for this visit.");
  }
  if (from && themeOf(next) !== document.documentElement.dataset.theme) ripple(() => change(next), from);
  else change(next);
}

export const useAppearance = (): Appearance => useStore(look);
