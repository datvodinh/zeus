import { flushSync } from "react-dom";

export interface Spot {
  x: number;
  y: number;
}

export function ripple(change: () => void, { x, y }: Spot) {
  const calm = matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (!("startViewTransition" in document) || calm) return change();
  const root = document.documentElement;
  const far = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
  root.style.setProperty("--rx", `${x}px`);
  root.style.setProperty("--ry", `${y}px`);
  root.style.setProperty("--rr", `${Math.ceil(far)}px`);
  root.dataset.ripple = "";
  void document
    .startViewTransition(() => flushSync(change))
    .finished.finally(() => {
      delete root.dataset.ripple;
    });
}
