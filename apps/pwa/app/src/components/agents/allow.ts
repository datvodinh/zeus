import type { Client, MachineVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { toast } from "../../lib/toast.ts";

const agentsOf = (m: MachineVm) => m.harnesses.filter((h) => h !== "script");

export function keptOff(m: MachineVm, info: Machine | undefined): string[] {
  return (info?.signIns ?? []).map((s) => s.harness).filter((h) => !m.harnesses.includes(h));
}

export function allowOn(c: Client, m: MachineVm, harness: string) {
  c.request("machineDecide", {
    machine: m.id,
    decision: "update",
    harnesses: [...agentsOf(m), harness],
  }).catch((e: Error) => toast(e.message));
}
