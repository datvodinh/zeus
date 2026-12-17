import { type RefObject, useLayoutEffect, useRef } from "react";

interface Place {
  x: number;
  y: number;
  flows: boolean;
}
interface Shape {
  height: number;
  parts: Place[];
}

function measure(bar: HTMLElement): Shape {
  const parts = Array.from(bar.children, (part) => {
    const box = part.getBoundingClientRect();
    return {
      x: box.left,
      y: box.top,
      flows: box.width > 0 && getComputedStyle(part).position !== "absolute",
    };
  });
  return { height: bar.offsetHeight, parts };
}

/** The Move motion as the app's styles give it ("300ms cubic-bezier(…)"), so the bar and the styles never differ. */
export function moveTiming(text: string): { duration: number; easing: string } | null {
  const found = /^\s*([\d.]+)(ms|s)\s+(.+?)\s*$/.exec(text);
  if (!found) return null;
  const [, length = "0", unit, easing = "ease"] = found;
  return { duration: Number(length) * (unit === "s" ? 1000 : 1), easing };
}

/** The bar's two shapes are one bar (design system 69): when `mark` goes on or off and the bar's height changes with
 * it, the bar grows or shrinks and each part slides from where it was to where it now is, all in the Move motion.
 * A bar whose height stays (a wide window) moves nothing. */
export function useSlide(bar: RefObject<HTMLElement | null>, mark: string, on: boolean): void {
  const seen = useRef(on);
  useLayoutEffect(() => {
    if (seen.current === on) return;
    seen.current = on;
    const el = bar.current;
    if (!el || typeof el.animate !== "function") return;
    if (typeof matchMedia !== "undefined" && matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const timing = moveTiming(getComputedStyle(el).getPropertyValue("--move"));
    if (!timing) return;
    el.classList.toggle(mark, !on);
    const from = measure(el);
    el.classList.toggle(mark, on);
    const to = measure(el);
    if (from.height === to.height) return;
    // Held at its start, the growth shows where the new shape puts each part in a bar of the old height.
    const grow = el.animate({ height: [`${from.height}px`, `${to.height}px`] }, timing);
    grow.pause();
    const held = measure(el);
    grow.play();
    Array.from(el.children).forEach((part, i) => {
      const a = from.parts[i];
      const b = held.parts[i];
      if (!a?.flows || !b?.flows) return;
      const dx = a.x - b.x;
      const dy = a.y - b.y;
      if (dx === 0 && dy === 0) return;
      part.animate({ transform: [`translate(${dx}px, ${dy}px)`, "translate(0, 0)"] }, timing);
    });
  }, [bar, mark, on]);
}
