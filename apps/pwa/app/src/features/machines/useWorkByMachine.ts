import type { MachineVm, ThreadVm } from "@app/client";
import { useView } from "../../hooks/useClient.ts";
import { useWorkingThreads } from "../../hooks/useProjects.ts";

/** A computer works while it says so or while a working thread's latest run is on it, so its tile, its page's
 * head and its Working on group never disagree. */
export function activityOf(m: MachineVm, working = 0): "work" | "idle" | "off" {
  if (!m.online) return "off";
  return m.activity === "work" || working > 0 ? "work" : "idle";
}

/** Working threads by the machine their latest run is on. */
export function useWorkByMachine(): Map<string, ThreadVm[]> {
  const working = useWorkingThreads();
  const runs = useView(
    working.map((t) => `thread:${t.id}`),
    (c) => working.map((t) => c.core.thread(t.id).runs.at(-1)?.machine ?? ""),
  );
  const out = new Map<string, ThreadVm[]>();
  working.forEach((t, i) => {
    const m = runs[i];
    if (!m) return;
    out.set(m, [...(out.get(m) ?? []), t]);
  });
  return out;
}
