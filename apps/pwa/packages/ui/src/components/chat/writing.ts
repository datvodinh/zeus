import { type RefObject, useEffect, useState } from "react";

/** Whether you are writing in the bar (design system 67): on from the moment it takes the focus until a touch or a
 * click anywhere outside it, which also drops the focus so a phone's keyboard closes. A phone-width bar is one row
 * at rest and two while you write; your draft stays either way. */
export function useWriting(bar: RefObject<HTMLElement | null>): { on: boolean; start: () => void } {
  const [on, setOn] = useState(false);
  useEffect(() => {
    if (!on) return;
    const outside = (e: PointerEvent) => {
      const el = bar.current;
      if (!el || el.contains(e.target as Node)) return;
      setOn(false);
      const at = document.activeElement;
      if (at instanceof HTMLElement && el.contains(at)) at.blur();
    };
    document.addEventListener("pointerdown", outside, true);
    return () => document.removeEventListener("pointerdown", outside, true);
  }, [on, bar]);
  return { on, start: () => setOn(true) };
}
