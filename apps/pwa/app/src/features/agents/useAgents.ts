import type { Agent, CoordinatorHost, Settings } from "@app/protocol";
import { kept } from "../../hooks/kept.ts";
import { useMachines } from "../../hooks/machines/useMachines.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { modelName, useModelNames } from "../../hooks/useModels.ts";
import { useNow } from "../../hooks/useNow.ts";
import { useSettings } from "../../hooks/useSettings.ts";
import { toast } from "../../lib/toast.ts";
import { type AgentVm, agentsOf } from "./agents.ts";

const records = kept(async (c) => (await c.call("agentList", {}, "agents")).agents);

export interface Agents {
  list: AgentVm[];
  loaded: boolean;
  hosts: CoordinatorHost[];
  save: (a: AgentVm, patch: Partial<Agent>) => void;
  setHosts: (hosts: CoordinatorHost[]) => void;
}

const fresh = (harness: string, s: Settings | undefined): Agent => ({
  $typeName: "protocol.v1.Agent",
  id: "",
  harness,
  model: "",
  machines: [],
  maxParallel: s?.maxParallelPerSubscription || 2,
  autoTests: false,
  autoEdits: false,
  autoPackages: false,
});

export function useAgents(): Agents {
  const c = useClient();
  const now = useNow(30_000);
  const all = records.useNow();
  const { s, save: saveSettings } = useSettings();
  const { machines, loaded } = useMachines();
  const fleet = useView(["fleet"], (x) => x.core.fleet());
  const hosts = s?.coordinatorHosts ?? [];
  useModelNames([...(all ?? []), ...hosts].map((x) => x.harness));
  const save = (a: AgentVm, patch: Partial<Agent>) => {
    const next = { ...(a.record ?? fresh(a.harness, s)), ...patch };
    const rest = all ?? [];
    const list = a.record ? rest.map((r) => (r.id === next.id ? next : r)) : [...rest, next];
    records
      .change(c, list, async () => {
        const r = await c.call("agentSet", { agent: next }, "agents");
        records.put(c, r.agents);
      })
      .catch((e: Error) => toast(e.message));
  };
  return {
    list: agentsOf({
      records: all ?? [],
      hosts,
      fleet: fleet.machines,
      machines,
      usage: fleet.usage,
      modelName,
      now,
    }),
    loaded: !!all && !!s && loaded && fleet.loaded,
    hosts,
    save,
    setHosts: (coordinatorHosts) => saveSettings({ coordinatorHosts }),
  };
}
