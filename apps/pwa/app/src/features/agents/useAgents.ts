import type { Agent, CoordinatorHost } from "@app/protocol";
import { useMachines, useMachinesAhead } from "../../hooks/machines/useMachines.ts";
import { agentRecords, saveAgent } from "../../hooks/useAgentRecords.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { modelName, useModelNames } from "../../hooks/useModels.ts";
import { useNow } from "../../hooks/useNow.ts";
import { useSettings } from "../../hooks/useSettings.ts";
import { toast } from "../../lib/toast.ts";
import { type AgentVm, agentsOf } from "./agents.ts";

export interface Agents {
  list: AgentVm[];
  loaded: boolean;
  hosts: CoordinatorHost[];
  save: (a: AgentVm, patch: Partial<Agent>) => void;
  spendCap: number;
  setSpendCap: (usd: number) => void;
}

/** Reads the agents before they are opened, so their page is whole in its first frame. */
export function useAgentsAhead() {
  const { s } = useSettings();
  useMachinesAhead();
  useModelNames([...(agentRecords.useNow() ?? []), ...(s?.coordinatorHosts ?? [])].map((x) => x.harness));
}

export function useAgents(): Agents {
  const c = useClient();
  const now = useNow(30_000);
  const all = agentRecords.useNow();
  const { s, save: saveSettings } = useSettings();
  const { machines, loaded } = useMachines();
  const fleet = useView(["fleet"], (x) => x.core.fleet());
  const hosts = s?.coordinatorHosts ?? [];
  useModelNames([...(all ?? []), ...hosts].map((x) => x.harness));
  return {
    list: agentsOf({
      records: all ?? [],
      settings: s,
      hosts,
      fleet: fleet.machines,
      machines,
      usage: fleet.usage,
      modelName,
      now,
    }),
    loaded: !!all && !!s && loaded && fleet.loaded,
    hosts,
    save: (a, patch) => void saveAgent(c, { ...a.record, ...patch }).catch((e: Error) => toast(e.message)),
    spendCap: s?.dailySpendCapUsd ?? 0,
    setSpendCap: (dailySpendCapUsd) => saveSettings({ dailySpendCapUsd }),
  };
}
