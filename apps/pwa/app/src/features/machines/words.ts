import type { MachineVm, ThreadVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { count, mark, midway } from "../../lib/format.ts";
import { systemName } from "../../lib/names.ts";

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
  return m.hostedProjects.length > 0 ? runs : "Free";
}

export function systemOf(m: MachineVm, info?: Machine): string {
  return [systemName(m.os), info?.hardware?.cpu || m.arch].filter(Boolean).join(", ");
}

const GB = 2 ** 30;

export function size(bytes: bigint | number): string {
  const gb = Number(bytes) / GB;
  if (gb >= 1000) return `${(gb / 1024).toFixed(1).replace(/\.0$/, "")} TB`;
  return `${gb >= 10 ? Math.round(gb) : gb.toFixed(1).replace(/\.0$/, "")} GB`;
}

export function loads(info: Machine | undefined): [string, string][] {
  const h = info?.hardware;
  if (!info || !h) return [];
  const l = info.online ? info.load : undefined;
  const all = Number(h.memoryBytes);
  const memory = l && l.memory >= 0 ? `${Math.round((l.memory * all) / GB)} of ${size(all)}` : size(all);
  const disk = l && l.diskFreeBytes > 0n ? `${size(l.diskFreeBytes)} free` : size(h.diskBytes);
  const rows: [string, string][] = [
    ["Processor", l && l.cpu >= 0 ? `${Math.round(l.cpu * 100)}%` : ""],
    ["Memory", all > 0 ? memory : ""],
    ["Disk", h.diskBytes > 0n ? disk : ""],
  ];
  return rows.filter(([, value]) => value);
}
