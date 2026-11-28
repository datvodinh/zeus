import type { MachineVm, ThreadVm } from "@app/client";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useWorkingThreads } from "../../hooks/useProjects.ts";

export function activityOf(m: MachineVm): "work" | "idle" | "off" {
  if (!m.online) return "off";
  return m.activity === "work" ? "work" : "idle";
}

/** Working threads by the machine their latest run is on. */
export function useWorkByMachine(): Map<string, ThreadVm[]> {
  const working = useWorkingThreads();
  const c = useClient();
  const runs = useView(
    working.map((t) => `thread:${t.id}`),
    (c) => working.map((t) => c.core.thread(t.id).runs.at(-1)?.machine ?? ""),
  );
  void c;
  const out = new Map<string, ThreadVm[]>();
  working.forEach((t, i) => {
    const m = runs[i];
    if (!m) return;
    out.set(m, [...(out.get(m) ?? []), t]);
  });
  return out;
}
