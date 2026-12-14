import type { ThreadView } from "@app/client";
import { useLoad } from "../../hooks/useClient.ts";
import { useWideWindow } from "../../hooks/useWide.ts";

/** The worker whose VS Code can open this thread's folder: the one its latest run is on, while that worker offers an
 * editor and is on. Wide windows only, as in Files, wherever the thread shows (the editor takes the main column). */
export function useThreadEditor(tv: ThreadView): { id: string; name: string } | undefined {
  const wide = useWideWindow();
  const machine = wide ? (tv.runs.at(-1)?.machine ?? "") : "";
  const list = useLoad(
    (c) => (machine ? c.call("machineList", {}, "machines") : Promise.resolve(undefined)),
    [machine],
  );
  const m = list.data?.machines.find((x) => x.id === machine);
  return m?.editor && m.online && m.status === "approved" ? { id: m.id, name: m.name } : undefined;
}
