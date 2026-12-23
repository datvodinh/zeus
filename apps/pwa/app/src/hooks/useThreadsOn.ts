import type { ThreadVm } from "@app/client";
import { useView } from "./useClient.ts";
import { useAllThreads } from "./useProjects.ts";

const holds = (t: ThreadVm) => !t.rested && (t.state === "working" || t.state === "needs_you");
const rank = (t: ThreadVm) => (t.state === "working" && t.active ? 0 : 1);

export function useThreadsOn(): Map<string, ThreadVm[]> {
  const open = useAllThreads().filter(holds);
  const machines = useView(
    open.map((t) => `thread:${t.id}`),
    (c) => open.map((t) => c.core.thread(t.id).runs.at(-1)?.machine ?? ""),
  );
  const out = new Map<string, ThreadVm[]>();
  open.forEach((t, i) => {
    const m = machines[i];
    if (m)
      out.set(
        m,
        [...(out.get(m) ?? []), t].toSorted((a, b) => rank(a) - rank(b)),
      );
  });
  return out;
}
