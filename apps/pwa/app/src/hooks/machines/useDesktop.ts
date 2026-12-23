import type { DesktopVm, ScreenFrame } from "@app/client";
import { useEffect, useState } from "react";
import { useClient } from "../useClient.ts";

const lastFrames = new Map<string, ScreenFrame>();

export function watchKey(d: DesktopVm | undefined, thumb: boolean, on: boolean): string {
  if (!d || !on || d.state !== "ready") return "";
  return !thumb && d.run ? `run:${d.run}` : d.id;
}

export function useFrames(key: string, thumb: boolean): ScreenFrame | null {
  const c = useClient();
  const [frame, setFrame] = useState<ScreenFrame | null>(null);
  useEffect(() => {
    setFrame(null);
    if (!key) return;
    return c.watchDesktop(key, { thumb }, (fr) => {
      if (fr.url) lastFrames.set(key, fr);
      setFrame(fr);
    });
  }, [c, key, thumb]);
  return frame ?? (key ? (lastFrames.get(key) ?? null) : null);
}

export const useDesktop = (d: DesktopVm | undefined, thumb: boolean, on = true): ScreenFrame | null =>
  useFrames(watchKey(d, thumb, on), thumb);

export const useSnapshot = (machine: string, on: boolean): ScreenFrame | null =>
  useFrames(on ? `snapshot:${machine}` : "", true);
