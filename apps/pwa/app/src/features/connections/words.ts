import type { ConnectionUse, CredentialInfo } from "@app/protocol";
import { age } from "../../lib/format.ts";

const count = (n: number, one: string) => `${n} ${one}${n === 1 ? "" : "s"}`;

const threadsOf = (c: CredentialInfo) => c.allowed.filter((u) => u.thread);
const schedulesOf = (c: CredentialInfo) => c.allowed.filter((u) => u.schedule);

/** The page lists connections only: the GitHub token is the platform's git access, kept in Settings > Accounts. */
export const connectionsOf = (all: CredentialInfo[]) => all.filter((c) => c.kind === "connection");

export function firstLine(description: string): string {
  return (
    description
      .split("\n")
      .map((l) => l.trim())
      .find(Boolean) ?? ""
  );
}

export function allowedLine(c: CredentialInfo): string {
  const parts = [];
  const t = threadsOf(c).length;
  const s = schedulesOf(c).length;
  if (t) parts.push(count(t, "thread"));
  if (s) parts.push(count(s, "schedule"));
  return parts.length ? `Allowed in ${parts.join(" · ")}` : "Not allowed anywhere yet";
}

export function placeLine(u: ConnectionUse, now = Date.now()): string {
  const since = Number(u.sinceMs);
  const when = u.thread
    ? `thread · allowed ${age(since, now) === "now" ? "now" : `${age(since, now)} ago`}`
    : `schedule · saved ${new Date(since).toLocaleDateString([], { month: "short", day: "numeric" })}`;
  return [u.projectName, when].filter(Boolean).join(" · ");
}

export type Words = { title: string; message: string };

export const revokeWords = (name: string, thread: string): Words => ({
  title: `Revoke ${name} in “${thread}”?`,
  message: `Its run stops and its file goes. The thread asks you again the next time it needs ${name}.`,
});

export const revokeAllWords = (c: CredentialInfo): Words => ({
  title: `Revoke ${c.name} everywhere?`,
  message: `${count(threadsOf(c).length, "thread")} lose it and ask again. Schedules that name it keep it: change them in Schedules.`,
});

export function deleteWords(c: CredentialInfo): Words {
  const t = threadsOf(c).length;
  const s = schedulesOf(c).length;
  const lost = [
    t && `${count(t, "thread")} lose it`,
    s && `${count(s, "schedule")} no longer ${s === 1 ? "names" : "name"} it`,
  ];
  const head = lost.filter(Boolean).join(", ");
  return {
    title: `Delete ${c.name}?`,
    message: head
      ? `${head}, and its values are deleted from the vault.`
      : "Its values are deleted from the vault.",
  };
}
