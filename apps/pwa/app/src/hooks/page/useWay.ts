import { useState } from "react";

export function useWay(at: number): number {
  const [seen, setSeen] = useState({ at, way: 0 });
  if (seen.at !== at) setSeen({ at, way: at > seen.at ? 1 : -1 });
  return seen.way;
}
