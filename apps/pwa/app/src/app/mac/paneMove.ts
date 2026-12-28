import { useEffect, useState } from "react";

const paneMoveMs = 530;

interface Move {
  moving: "in" | "out" | "cut";
  from?: string;
}

/** Another place of the app has other columns, so it is there at once with them. */
export function usePaneMove(path: string, spot: string, open: boolean): Partial<Move> {
  const [seen, setSeen] = useState({ path, spot, open });
  const [move, setMove] = useState<Move>();
  if (seen.path !== path || seen.spot !== spot || seen.open !== open) {
    setSeen({ path, spot, open });
    if (seen.spot !== spot) setMove({ moving: "cut" });
    else if (seen.open !== open) setMove(open ? { moving: "in" } : { moving: "out", from: seen.path });
  }
  useEffect(() => {
    if (!move) return;
    const t = setTimeout(() => setMove(undefined), paneMoveMs);
    return () => clearTimeout(t);
  }, [move]);
  return move ?? {};
}
