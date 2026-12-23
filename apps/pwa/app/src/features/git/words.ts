import type { PullVm } from "@app/client";
import type { ChangedFile, ChangedFiles, CheckRun } from "@app/protocol";
import { clock } from "../../lib/format.ts";
import { splitPath } from "../../lib/git.ts";

const counted = (n: number) => `${n} ${n === 1 ? "check" : "checks"}`;

export function checksWords(state: string, checks: CheckRun[]): string {
  if (state !== "failed" && state !== "running" && state !== "passed") return "";
  return checks.length
    ? `${counted(checks.filter((c) => c.state === state).length)} ${state}`
    : `Checks ${state}`;
}

const ends: Record<string, string> = { merged: "Merged", closed: "Closed", draft: "A draft" };

export function pullWords(p: PullVm, just: boolean): string {
  const end = ends[p.state] ?? "";
  return [`#${p.number} into ${p.base}.`, just && p.state === "merged" ? "Merged just now" : end]
    .filter(Boolean)
    .join(" ");
}

export const isLive = (state: string) => state === "open" || state === "draft";

export function workWords(w: ChangedFiles): string {
  const asOf = Number(w.asOfMs);
  if (!w.machineOnline && w.machineName)
    return `${w.machineName} is offline${asOf > 0 ? `. As of ${clock(asOf)}` : ""}`;
  return `On ${w.branch}, ${w.pushed ? "no pull request yet" : "not pushed yet"}`;
}

export function noLines(f: ChangedFile): string {
  if (f.binary) return "Binary file";
  if (f.truncated) return "Too large to show";
  return f.oldPath ? `Was ${f.oldPath}` : "No changed lines";
}

export function shortNames(files: { path: string }[]): Map<string, string> {
  const seen = new Map<string, number>();
  for (const f of files) {
    const { name } = splitPath(f.path);
    seen.set(name, (seen.get(name) ?? 0) + 1);
  }
  return new Map(
    files.map((f) => {
      const { name, dir } = splitPath(f.path);
      return [f.path, dir && (seen.get(name) ?? 0) > 1 ? `${splitPath(dir).name}/${name}` : name];
    }),
  );
}

const ROOM = 900;

export function openAtFirst(files: ChangedFile[], path?: string): ReadonlySet<string> {
  const open = new Set<string>();
  let room = ROOM;
  for (const f of files) {
    const size = f.additions + f.deletions;
    if (f.path !== path && size > room) continue;
    open.add(f.path);
    room -= size;
  }
  return open;
}
