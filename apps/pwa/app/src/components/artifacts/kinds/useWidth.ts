import { useLayoutEffect, useRef, useState } from "react";

/** An element's size in CSS pixels, kept as it resizes; `start` until it is measured. */
export function useSize<T extends HTMLElement>(start: { w: number; h: number }) {
  const ref = useRef<T>(null);
  const [size, setSize] = useState(start);
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;
    const fit = () => {
      const w = el.clientWidth;
      const h = el.clientHeight;
      if (w) setSize((s) => (s.w === w && s.h === h ? s : { w, h }));
    };
    fit();
    if (typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(fit);
    ro.observe(el);
    return () => ro.disconnect();
  }, []);
  return { ref, ...size };
}
