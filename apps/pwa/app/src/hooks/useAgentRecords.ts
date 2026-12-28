import type { Client } from "@app/client";
import type { Agent } from "@app/protocol";
import { kept } from "./kept.ts";

export const agentRecords = kept(async (c) => (await c.call("agentList", {}, "agents")).agents);

export function saveAgent(c: Client, next: Agent): Promise<void> {
  const others = (agentRecords.now(c) ?? []).filter((r) => r.harness !== next.harness);
  return agentRecords.change(c, [...others, next], () => c.request("agentSet", { agent: next }));
}
