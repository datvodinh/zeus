import { useEffect, useState } from "react";

/** How long the pane takes to slide in or out (motion.css, pane-in and pane-out). */
export const paneMoveMs = 250;

/** The pane's move (design system 67): it slides in while the chat column narrows with it, and stays on screen,
 * sliding out, until the column is wide again. `moving` is "in" or "out" meanwhile; `from` is the address whose
 * pane is sliding out, for the window to keep drawing it. */
export function usePaneMove(path: string, open: boolean): { moving?: "in" | "out"; from?: string } {
  const [seen, setSeen] = useState({ path, open });
  const [move, setMove] = useState<{ moving: "in" | "out"; from?: string }>();
  if (seen.path !== path || seen.open !== open) {
    setSeen({ path, open });
    if (seen.open !== open) setMove(open ? { moving: "in" } : { moving: "out", from: seen.path });
  }
  useEffect(() => {
    if (!move) return;
    const t = setTimeout(() => setMove(undefined), paneMoveMs);
    return () => clearTimeout(t);
  }, [move]);
  return move ?? {};
}
