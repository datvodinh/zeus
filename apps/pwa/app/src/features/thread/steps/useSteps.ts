import type { StepsView } from "@app/client";
import { useCallback, useEffect, useRef } from "react";
import { useClient, useView } from "../../../hooks/useClient.ts";

/** A thread's steps list: pages `thread.steps` when the thread opens, and the next page when asked. */
export function useSteps(thread: string): { view: StepsView; next: () => void } {
  const c = useClient();
  const view = useView([`thread:${thread}`], (c) => c.core.steps(thread));
  const busy = useRef(false);
  const next = useCallback(() => {
    if (busy.current) return;
    busy.current = true;
    c.pageSteps(thread)
      .catch(() => {})
      .finally(() => {
        busy.current = false;
      });
  }, [c, thread]);
  useEffect(() => {
    if (!c.core.steps(thread).loaded) next();
  }, [c, thread, next]);
  return { view, next };
}
