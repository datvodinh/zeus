import type { DesktopVm, ScreenFrame } from "@app/client";
import { useEffect, useState } from "react";
import { useClient } from "../../hooks/useClient.ts";

// The last picture of each desktop, so a tile or page that mounts again shows it before the next frame.
const lastFrames = new Map<string, ScreenFrame>();

/** What a view watches of a desktop: its own id for a thumbnail, its run for an agent's full view (video when the
 * broker has LiveKit), nothing while it is off, booting or locked. */
export function watchKey(d: DesktopVm | undefined, thumb: boolean, on: boolean): string {
  if (!d || !on || d.state !== "ready") return "";
  return !thumb && d.run ? `run:${d.run}` : d.id;
}

/** A desktop's latest picture while mounted: its thumbnail for a tile, or the full view. */
export function useDesktop(d: DesktopVm | undefined, thumb: boolean, on = true): ScreenFrame | null {
  const c = useClient();
  const key = watchKey(d, thumb, on);
  const [f, setF] = useState<ScreenFrame | null>(null);
  useEffect(() => {
    setF(null);
    if (!key) return;
    return c.watchDesktop(key, { thumb }, (fr) => {
      if (fr.url) lastFrames.set(key, fr);
      setF(fr);
    });
  }, [c, key, thumb]);
  if (!f && key) {
    const last = lastFrames.get(key);
    if (last) return last;
  }
  return f;
}
