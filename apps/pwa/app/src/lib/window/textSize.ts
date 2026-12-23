import { useSyncExternalStore } from "react";

/** Settings > Text size: the iPhone's five Dynamic Type sizes over its default, applied as `zoom` on <html>. Kept in
 * this browser's localStorage like Appearance; index.html applies it before the first paint. */
export const textSizes = [0.89, 1, 1.1, 1.21, 1.47] as const;
export const defaultStep = 1;
const key = "textSize";

export function stepOf(v: string | null): number {
  const n = Number(v);
  return v !== null && Number.isInteger(n) && n >= 0 && n < textSizes.length ? n : defaultStep;
}

const read = (): string | null => {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
};

let step = stepOf(read());
const listeners = new Set<() => void>();

function apply() {
  const z = textSizes[step] ?? 1;
  document.documentElement.style.zoom = z === 1 ? "" : String(z);
}

/** Called once at start: another tab's change follows here too. */
export function startTextSize() {
  apply();
  addEventListener("storage", (e) => {
    if (e.key !== key) return;
    step = stepOf(read());
    apply();
    for (const l of listeners) l();
  });
}

export function setTextSize(next: number) {
  step = stepOf(String(next));
  try {
    localStorage.setItem(key, String(step));
  } catch {
    // Private windows may refuse storage: the size then lasts for this visit.
  }
  apply();
  for (const l of listeners) l();
}

export function useTextSize(): number {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => step,
  );
}

/** The root's zoom. Pointer and box coordinates are on the screen's scale while a fixed element's left and top are
 * multiplied by the zoom, so what is placed at a pointer divides by it (spike S2). */
export function rootZoom(): number {
  if (typeof document === "undefined") return 1;
  const z = Number.parseFloat(document.documentElement.style.zoom || "1");
  return Number.isFinite(z) && z > 0 ? z : 1;
}
