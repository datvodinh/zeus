import { useEffect } from "react";

/** A swipe from the left edge goes back, as on the iPhone. Only in the installed app: in a tab the browser's own
 * edge swipe does it, and both would go back twice. */
export function useEdgeBack(on: boolean) {
  useEffect(() => {
    if (!on || !matchMedia("(display-mode: standalone)").matches) return;
    let start: { x: number; y: number } | null = null;
    const down = (e: TouchEvent) => {
      const t = e.touches[0];
      start = t && t.clientX < 20 ? { x: t.clientX, y: t.clientY } : null;
    };
    const move = (e: TouchEvent) => {
      const t = e.touches[0];
      if (!start || !t) return;
      if (t.clientX - start.x > 70 && Math.abs(t.clientY - start.y) < 40) {
        start = null;
        history.back();
      }
    };
    window.addEventListener("touchstart", down, { passive: true });
    window.addEventListener("touchmove", move, { passive: true });
    return () => {
      window.removeEventListener("touchstart", down);
      window.removeEventListener("touchmove", move);
    };
  }, [on]);
}
