import type { MachineVm, UsageVm } from "@app/client";
import type { Agent, CoordinatorHost, Machine, MachineSignIn } from "@app/protocol";
import { signsIn } from "../../components/agents/SignInSheet.tsx";
import { signInOn } from "../../components/agents/signs.ts";
import { clock } from "../../lib/format.ts";
import { harnessName } from "../../lib/names.ts";

const order = ["claude-code", "codex", "gemini-cli", "opencode", "grok-build", "computer-use"];
const rare = new Set(["computer-use"]);

export interface Limit {
  used: number;
  resetsMs: number;
}

export interface Limits {
  session?: Limit;
  week?: Limit;
  key?: { spent: number; cap: number };
  until: number;
}

export interface Found {
  id: string;
  name: string;
  sign: MachineSignIn | undefined;
}

export interface AgentVm {
  harness: string;
  name: string;
  record: Agent | undefined;
  host: number;
  on: Found[];
  limits: Limits;
  out: boolean;
  line: string;
}

export interface Known {
  records: Agent[];
  hosts: CoordinatorHost[];
  fleet: MachineVm[];
  machines: Machine[];
  usage: UsageVm[];
  modelName: (id: string) => string;
  now: number;
}

export const agentName = (h: string) => harnessName[h] ?? h;
export const shortName = (h: string) => (h === "claude-code" ? "Claude" : agentName(h));

export function limitsOf(usage: UsageVm[], harness: string, now: number): Limits {
  const plan = usage.find((u) => u.login === `${harness}:subscription`);
  const key = usage.find((u) => u.login === `${harness}:api_key`);
  const at = (name: string): Limit | undefined => {
    const w = plan?.windows.find((x) => x.name === name);
    if (!w) return undefined;
    const over = w.resetsMs > 0 && w.resetsMs <= now;
    return { used: over ? 0 : w.utilization, resetsMs: over ? 0 : w.resetsMs };
  };
  return {
    session: at("session"),
    week: at("week"),
    key: key && { spent: key.spendTodayUsd, cap: key.spendCapUsd },
    until: plan?.status === "limited" && plan.resetsMs > now ? plan.resetsMs : 0,
  };
}

export function busyWords(hosts: CoordinatorHost[], i: number, modelName: (id: string) => string): string {
  const before = hosts[i - 1];
  if (!before) return "";
  const same = before.harness === hosts[i]?.harness;
  return `Steps in when ${same ? modelName(before.model) : shortName(before.harness)} is busy`;
}

function placesOf(on: Found[]): string {
  const signed = on.filter((m) => m.sign?.state === "yes");
  const some = signed.length > 0 ? signed : on;
  return some.length === 1 ? `On ${some[0]?.name}` : `On ${some.length} machines`;
}

function lineOf(a: Omit<AgentVm, "line">, k: Known): string {
  if (a.limits.until) return `At its limit until ${clock(a.limits.until)}`;
  if (a.host >= 0 && k.hosts[a.host]?.noLogin) return "No machine is signed in";
  if (a.host === 0) return "Runs your projects";
  if (a.host > 0) return busyWords(k.hosts, a.host, k.modelName);
  if (a.on.length === 0) return "Not on a machine yet";
  return a.out ? "Not signed in" : placesOf(a.on);
}

const rank = (a: AgentVm) => {
  if (a.host >= 0) return a.host;
  if (a.on.length === 0) return 300;
  return a.out ? 200 : 100;
};

export function agentsOf(k: Known): AgentVm[] {
  const all = order.map((harness) => agentOf(k, harness));
  return all
    .filter((a) => !rare.has(a.harness) || a.record || a.on.length > 0)
    .toSorted((a, b) => rank(a) - rank(b));
}

function agentOf(k: Known, harness: string): AgentVm {
  const on = k.fleet
    .filter((m) => m.status === "approved" && m.harnesses.includes(harness))
    .map((m) => {
      const info = k.machines.find((x) => x.id === m.id);
      return { id: m.id, name: m.name, sign: info && signInOn(info, harness) };
    });
  const a = {
    harness,
    name: agentName(harness),
    record: k.records.find((r) => r.harness === harness),
    host: k.hosts.findIndex((h) => h.harness === harness),
    on,
    limits: limitsOf(k.usage, harness, k.now),
    out: on.length > 0 && signsIn(harness) && on.every((m) => m.sign?.state === "no"),
  };
  return { ...a, line: lineOf(a, k) };
}

export function moved<T>(list: T[], from: number, to: number): T[] {
  const next = [...list];
  const [x] = next.splice(from, 1);
  if (x !== undefined) next.splice(to, 0, x);
  return next;
}

export function runBy(hosts: CoordinatorHost[], harness: string, on: boolean): CoordinatorHost[] {
  const mine = hosts.filter((h) => h.harness === harness);
  const rest = hosts.filter((h) => h.harness !== harness);
  if (!on) return rest;
  return [...(mine.length > 0 ? mine : [hostOf(harness)]), ...rest];
}

export const hostOf = (harness: string, model = ""): CoordinatorHost => ({
  $typeName: "protocol.v1.CoordinatorHost",
  harness,
  model,
  noLogin: false,
});
