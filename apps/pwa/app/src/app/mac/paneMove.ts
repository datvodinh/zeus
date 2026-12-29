import { useEffect, useState } from "react";

const paneMoveMs = 530;

interface Move {
  /** A pane comes or goes, or you go to another place of the app (`turn`), which has other columns. */
  moving: "in" | "out" | "turn";
  from?: string;
}

export function usePaneMove(path: string, spot: string, open: boolean): Partial<Move> {
  const [seen, setSeen] = useState({ path, spot, open });
  const [move, setMove] = useState<Move>();
  if (seen.path !== path || seen.spot !== spot || seen.open !== open) {
    setSeen({ path, spot, open });
    if (seen.spot !== spot) setMove({ moving: "turn", from: seen.path });
    else if (seen.open !== open) setMove(open ? { moving: "in" } : { moving: "out", from: seen.path });
  }
  useEffect(() => {
    if (!move) return;
    const t = setTimeout(() => setMove(undefined), paneMoveMs);
    return () => clearTimeout(t);
  }, [move]);
  return move ?? {};
}
