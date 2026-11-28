import { useEffect, useState } from "react";

export function useNow(everyMs = 30000): number {
  const [n, setN] = useState(Date.now());
  useEffect(() => {
    const t = setInterval(() => setN(Date.now()), everyMs);
    return () => clearInterval(t);
  }, [everyMs]);
  return n;
}
