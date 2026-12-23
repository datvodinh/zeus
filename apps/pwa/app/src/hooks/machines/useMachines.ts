import type { Machine } from "@app/protocol";
import { useEffect } from "react";
import { useClient, useLoad } from "../useClient.ts";

export function useMachines(every = 0): { machines: Machine[]; loaded: boolean; reload: () => void } {
  const c = useClient();
  const { data, reload } = useLoad((x) => x.call("machineList", {}, "machines"), []);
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
  useEffect(() => {
    if (!every) return;
    const t = setInterval(reload, every);
    return () => clearInterval(t);
  }, [every, reload]);
  return { machines: data?.machines ?? [], loaded: !!data, reload };
}
