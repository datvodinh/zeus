import type { ScreenFrame } from "@app/client";
import { useEffect, useState } from "react";
import { useClient } from "./useClient.ts";

/** Latest frame of a run's live screen while mounted. */
// The last picture of each run, so a screen that stops (between turns, process closed) keeps its frame.
const lastFrames = new Map<string, ScreenFrame>();

export function useScreen(run: string | undefined, on = true): ScreenFrame | null {
  const c = useClient();
  const [f, setF] = useState<ScreenFrame | null>(null);
  useEffect(() => {
    setF(null);
    if (!run || !on) return;
    return c.watchScreen(run, (fr) => {
      if (fr?.url) lastFrames.set(run, fr);
      setF(fr);
    });
  }, [c, run, on]);
  if (!f && run) {
    const last = lastFrames.get(run);
    if (last?.url) return { ...last, video: undefined };
  }
  return f;
}
