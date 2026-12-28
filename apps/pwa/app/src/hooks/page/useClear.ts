import { useState } from "react";

/** Whether a list has nothing in it, so that there is no column for it. While it is read it is as it was. */
export function useClear(loaded: boolean, count: number): boolean {
  const [clear, setClear] = useState(false);
  const now = loaded ? count === 0 : clear;
  if (now !== clear) setClear(now);
  return now;
}
