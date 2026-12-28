import type { MachineVm, ThreadVm } from "@app/client";
import { count, mark, midway } from "../../lib/format.ts";

function offSince(ms: number): string {
  return ms ? `Offline since ${midway(mark(ms))}` : "Offline";
}

export function lineOf(m: MachineVm, threads: ThreadVm[]): string {
  if (m.status === "pending") return "Wants to join";
  if (!m.online) return offSince(m.lastSeenMs);
  if (m.role === "capability") return count(m.commands.length, "command");
  const runs = `Runs ${count(m.hostedProjects.length, "project")}`;
  if (m.role === "coordinator") return runs;
  if (threads[0]) return threads[0].title;
  if (m.activity === "work") return "Working";
  return m.hostedProjects.length > 0 ? runs : "Nothing running";
}
