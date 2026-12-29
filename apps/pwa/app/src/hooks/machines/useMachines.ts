import type { Client } from "@app/client";
import type { Machine } from "@app/protocol";
import { useEffect } from "react";
import { useClient, useLoad } from "../useClient.ts";

const KEPT = "machines";
const read = (c: Client) => c.call("machineList", {}, "machines");

/** Reads the machines once, before a page that shows them is opened. */
export function useMachinesAhead() {
  useLoad(read, [], KEPT);
}

export function useMachines(every = 0): { machines: Machine[]; loaded: boolean; reload: () => void } {
  const c = useClient();
  const { data, reload } = useLoad(read, [], KEPT);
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
