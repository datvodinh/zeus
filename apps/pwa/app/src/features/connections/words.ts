import type { ConnectionUse, CredentialInfo } from "@app/protocol";
import { age, count } from "../../lib/format.ts";

/** From here on a list of keys has a search. */
export const MANY = 12;

export const keyPath = (name: string) => `/machines/connections/${encodeURIComponent(name)}`;

export function matching(list: CredentialInfo[], q: string): CredentialInfo[] {
  const word = q.trim().toLowerCase();
  return list.filter((c) => `${c.name}\n${c.description}`.toLowerCase().includes(word));
}

export const threadsOf = (c: CredentialInfo) => c.allowed.filter((u) => u.thread);
export const schedulesOf = (c: CredentialInfo) => c.allowed.filter((u) => u.schedule);

export function firstLine(description: string): string {
  return (
    description
      .split("\n")
      .map((l) => l.trim())
      .find(Boolean) ?? ""
  );
}

export function allowedLine(c: CredentialInfo): string {
  const t = threadsOf(c).length;
  const s = schedulesOf(c).length;
  const parts = [t && count(t, "thread"), s && count(s, "schedule")].filter(Boolean);
  return parts.join(", ") || "None yet";
}

export function placeLine(u: ConnectionUse, now = Date.now()): string {
  const since = Number(u.sinceMs);
  if (!u.thread) return [u.projectName, "schedule"].filter(Boolean).join(", ");
  if (u.running) return [u.projectName, "in use"].filter(Boolean).join(", ");
  const at = age(since, now);
  return [u.projectName, at === "now" ? "allowed now" : `allowed ${at} ago`].filter(Boolean).join(", ");
}

export interface Words {
  ask: string;
  words: string;
}

export const revokeWords = (name: string, thread: string): Words => ({
  ask: `Stop “${thread}” using ${name}?`,
  words: `Its run stops. The thread asks you again the next time it needs ${name}.`,
});

export function revokeAllWords(c: CredentialInfo): Words {
  const n = threadsOf(c).length;
  const lose = `${count(n, "thread")} ${n === 1 ? "loses it and asks" : "lose it and ask"} again.`;
  return {
    ask: `Stop every thread using ${c.name}?`,
    words: schedulesOf(c).length > 0 ? `${lose} Schedules keep it.` : lose,
  };
}

export const keyOk = (k: string) => /^[A-Z_][A-Z0-9_]{0,63}$/.test(k);

export const hostsOf = (s: string) =>
  s
    .split(/[\s,]+/)
    .map((h) => h.trim().toLowerCase())
    .filter(Boolean);

export interface Value {
  key: string;
  value: string;
}

export const ready = (description: string, values: Value[]) =>
  description.trim() !== "" &&
  values.length > 0 &&
  values.every((v) => keyOk(v.key.trim()) && v.value.trim() !== "");
