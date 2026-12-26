import type { Client, StepRowVm } from "@app/client";
import { useCallback, useEffect, useMemo, useRef } from "react";
import { useClient, useView } from "../../hooks/useClient.ts";

export interface StepsOf {
  byCall: ReadonlyMap<string, StepRowVm>;
  count: number;
  more: boolean;
  next: () => void;
}

const read = (c: Client, thread: string) => (thread ? c.core.steps(thread) : undefined);

export function useSteps(thread: string): StepsOf {
  const c = useClient();
  const view = useView(thread ? [`thread:${thread}`] : [], (c) => read(c, thread));
  const busy = useRef(false);
  const next = useCallback(() => {
    if (busy.current || !thread) return;
    busy.current = true;
    c.pageSteps(thread)
      .catch(() => {})
      .finally(() => {
        busy.current = false;
      });
  }, [c, thread]);
  useEffect(() => {
    if (thread && !read(c, thread)?.loaded) next();
  }, [c, thread, next]);
  const rows = view?.rows;
  const byCall = useMemo(() => new Map((rows ?? []).filter((r) => r.call).map((r) => [r.call, r])), [rows]);
  return { byCall, count: rows?.length ?? 0, more: !!view?.more, next };
}
