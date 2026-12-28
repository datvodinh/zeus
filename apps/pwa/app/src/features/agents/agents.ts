import type { MachineVm, UsageVm } from "@app/client";
import {
  type Agent,
  AgentSchema,
  type CoordinatorHost,
  type Machine,
  type MachineSignIn,
  type Settings,
} from "@app/protocol";
import { create } from "@bufbuild/protobuf";
import { keptOff } from "../../components/agents/allow.ts";
import { signsIn } from "../../components/agents/signin/ways.ts";
import { signInOn } from "../../components/agents/signs.ts";
import { clock } from "../../lib/format.ts";
import { harnessName } from "../../lib/names.ts";

const order = ["claude-code", "codex", "gemini-cli", "opencode", "grok-build", "computer-use"];
const rare = new Set(["computer-use"]);

export interface Limit {
  used: number;
  resetsMs: number;
}

interface Limits {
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
  record: Agent;
  host: number;
  on: Found[];
  off: MachineVm[];
  limits: Limits;
  out: boolean;
  line: string;
}

export interface Known {
  records: Agent[];
  settings: Settings | undefined;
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

function busyWords(hosts: CoordinatorHost[], i: number, modelName: (id: string) => string): string {
  const before = hosts[i - 1];
  if (!before) return "";
  const same = before.harness === hosts[i]?.harness;
  return `Steps in when ${same ? modelName(before.model) : shortName(before.harness)} is busy`;
}

const places = (on: { name: string }[]) => (on.length === 1 ? on[0]?.name : `${on.length} machines`);

function placesOf(on: Found[]): string {
  const signed = on.filter((m) => m.sign?.state === "yes");
  return `On ${places(signed.length > 0 ? signed : on)}`;
}

function lineOf(a: Omit<AgentVm, "line">, k: Known): string {
  if (a.limits.until) return `At its limit until ${clock(a.limits.until)}`;
  if (a.host >= 0 && k.hosts[a.host]?.noLogin) return "No machine is signed in";
  if (a.host === 0) return "Runs your projects";
  if (a.host > 0) return busyWords(k.hosts, a.host, k.modelName);
  if (a.on.length === 0) return a.off.length > 0 ? `Found on ${places(a.off)}` : "Not on a machine yet";
  return a.out ? "Not signed in" : placesOf(a.on);
}

const rank = (a: AgentVm) => {
  if (a.host >= 0) return a.host;
  if (a.on.length === 0) return a.off.length > 0 ? 250 : 300;
  return a.out ? 200 : 100;
};

export function agentsOf(k: Known): AgentVm[] {
  const all = order.map((harness) => agentOf(k, harness));
  return all
    .filter((a) => !rare.has(a.harness) || a.record.id || a.on.length + a.off.length > 0)
    .toSorted((a, b) => rank(a) - rank(b));
}

function fresh(harness: string, s: Settings | undefined): Agent {
  return create(AgentSchema, { harness, maxParallel: s?.maxParallelPerSubscription || 3 });
}

function agentOf(k: Known, harness: string): AgentVm {
  const infoOf = (m: MachineVm) => k.machines.find((x) => x.id === m.id);
  const joined = k.fleet.filter((m) => m.status === "approved");
  const on = joined
    .filter((m) => m.harnesses.includes(harness))
    .map((m) => {
      const info = infoOf(m);
      return { id: m.id, name: m.name, sign: info && signInOn(info, harness) };
    });
  const a = {
    harness,
    name: agentName(harness),
    record: k.records.find((r) => r.harness === harness) ?? fresh(harness, k.settings),
    host: k.hosts.findIndex((h) => h.harness === harness),
    on,
    off: joined.filter((m) => keptOff(m, infoOf(m)).includes(harness)),
    limits: limitsOf(k.usage, harness, k.now),
    out: on.length > 0 && signsIn(harness) && on.every((m) => m.sign?.state === "no"),
  };
  return { ...a, line: lineOf(a, k) };
}

export const agentPath = (a: AgentVm) => `/machines/agents/${a.harness}`;
export const isAgent = (a: AgentVm, id: string | undefined) =>
  !!id && (a.harness === id || a.record.id === id);

export function usedLine({ limits: { session, week } }: AgentVm): string {
  const parts = [session && `session ${percent(session)}`, week && `week ${percent(week)}`];
  const line = parts.filter(Boolean).join(", ");
  return line.charAt(0).toUpperCase() + line.slice(1);
}

export const percent = (of: Limit) => `${Math.round(of.used * 100)}%`;

export const hostOf = (harness: string, model = ""): CoordinatorHost => ({
  $typeName: "protocol.v1.CoordinatorHost",
  harness,
  model,
  noLogin: false,
});

export const spendCaps = (now: number) =>
  [...new Set([0, 5, 10, 20, 50, 100, now])]
    .toSorted((a, b) => a - b)
    .map((usd) => ({ value: String(usd), label: usd === 0 ? "No limit" : `$${usd}` }));
