import type { Machine } from "@app/protocol";
import { useEffect } from "react";
import { useClient, useLoad } from "../../hooks/useClient.ts";

/** One worker's row as the broker has it now: asked for again when the broker says that a worker changed. */
export function useMachineRow(id: string): { m: Machine | undefined; reload: () => void } {
  const c = useClient();
  const list = useLoad((c) => c.call("machineList", {}, "machines"), [id]);
  const { reload } = list;
  useEffect(() => {
    const stop = c.watch(["fleet"]);
    const off = c.onChange((stream) => {
      if (stream === "fleet") reload();
    });
    return () => {
      off();
      stop();
    };
  }, [c, reload]);
  return { m: list.data?.machines.find((m) => m.id === id), reload };
}
