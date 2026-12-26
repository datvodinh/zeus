import { store, useStore } from "../store.ts";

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

const step = store(stepOf(read()));

function apply(next: number) {
  step.set(next);
  const z = textSizes[next] ?? 1;
  document.documentElement.style.zoom = z === 1 ? "" : String(z);
}

/** Called once at start: another tab's change follows here too. */
export function startTextSize() {
  apply(step.get());
  addEventListener("storage", (e) => {
    if (e.key === key) apply(stepOf(read()));
  });
}

export function setTextSize(next: number) {
  const n = stepOf(String(next));
  try {
    localStorage.setItem(key, String(n));
  } catch {
    // Private windows may refuse storage: the size then lasts for this visit.
  }
  apply(n);
}

export const useTextSize = (): number => useStore(step);

/** The root's zoom. Pointer and box coordinates are on the screen's scale while a fixed element's left and top are
 * multiplied by the zoom, so what is placed at a pointer divides by it (spike S2). */
export function rootZoom(): number {
  if (typeof document === "undefined") return 1;
  const z = Number.parseFloat(document.documentElement.style.zoom || "1");
  return Number.isFinite(z) && z > 0 ? z : 1;
}
