import { useEffect, useState } from "react";

export const paneMoveMs = 530;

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
