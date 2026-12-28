import type { Client, MachineVm } from "@app/client";
import type { Agent, Machine } from "@app/protocol";
import { saveAgent } from "../../hooks/useAgentRecords.ts";
import { toast } from "../../lib/toast.ts";

const agentsOf = (m: MachineVm) => m.harnesses.filter((h) => h !== "script");

export const uses = (record: Pick<Agent, "machines"> | undefined, machine: string) =>
  !record?.machines.length || record.machines.includes(machine);

export function keptOff(m: MachineVm, info: Machine | undefined): string[] {
  return (info?.signIns ?? []).map((s) => s.harness).filter((h) => !m.harnesses.includes(h));
}

export function agentsUsed(m: MachineVm, info: Machine | undefined, records: Agent[]) {
  const here = agentsOf(m);
  const used = here.filter((h) => uses(recordOf(records, h), m.name));
  return { used, others: [...here.filter((h) => !used.includes(h)), ...keptOff(m, info)] };
}

export async function startUsing(c: Client, m: MachineVm, harness: string, record: Agent | undefined) {
  try {
    if (!m.harnesses.includes(harness))
      await c.request("machineDecide", {
        machine: m.id,
        decision: "update",
        harnesses: [...agentsOf(m), harness],
      });
    if (record && !uses(record, m.name))
      await saveAgent(c, { ...record, machines: [...record.machines, m.name] });
  } catch (e) {
    toast((e as Error).message);
  }
}

export const recordOf = (records: Agent[], harness: string) => records.find((r) => r.harness === harness);
