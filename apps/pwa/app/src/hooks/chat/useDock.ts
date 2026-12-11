import { type RefObject, useLayoutEffect } from "react";
import { rootZoom } from "../../lib/textSize.ts";

/** Keeps `--ctop` on a chat column, the input box's top above the column's bottom, so what floats over the box
 * (scroll to bottom, Resolve) sits 12 above it however tall the box grows. */
export function useDock(ref: RefObject<HTMLElement | null>) {
  useLayoutEffect(() => {
    const col = ref.current;
    const box = col?.querySelector<HTMLElement>(".composer");
    if (!col || !box) return;
    const f = () => {
      const top = (col.getBoundingClientRect().bottom - box.getBoundingClientRect().top) / rootZoom();
      col.style.setProperty("--ctop", `${Math.round(top)}px`);
    };
    f();
    // jsdom lays nothing out and has no observer.
    if (typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(f);
    ro.observe(box);
    ro.observe(col);
    return () => ro.disconnect();
  }, [ref]);
}
