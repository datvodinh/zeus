import type { FileEntry } from "@app/protocol";
import { isDir, readOnly } from "./words.ts";

const byName = (a: FileEntry, b: FileEntry) =>
  a.name.localeCompare(b.name, undefined, { sensitivity: "base" });

const byAge = (a: FileEntry, b: FileEntry) => Number(b.modifiedMs - a.modifiedMs);

const rank = (p: string) => (p === "outputs" ? 0 : p === "uploads" ? 1 : p === "memory" ? 3 : 2);

export function rootFolders(list: FileEntry[]): FileEntry[] {
  return list
    .filter((e) => isDir(e) && e.path !== ".trash")
    .toSorted((a, b) => rank(a.path) - rank(b.path) || byName(a, b));
}

export const recent = (list: FileEntry[]) =>
  list
    .filter((e) => !isDir(e) && !readOnly(e))
    .toSorted(byAge)
    .slice(0, 4);

export const rootFiles = (list: FileEntry[]) => list.filter((e) => !isDir(e)).toSorted(byName);

export function ordered(list: FileEntry[]): FileEntry[] {
  const dirs = list.filter(isDir).toSorted(byName);
  const files = list.filter((e) => !isDir(e)).toSorted(byAge);
  const paths = new Set(files.map((f) => f.path));
  const out = [...dirs];
  for (const f of files) {
    if (f.conflictOf && paths.has(f.conflictOf)) continue;
    out.push(f, ...files.filter((x) => x.conflictOf === f.path));
  }
  return out;
}

export const memoryNames: Record<string, string> = {
  "memory/rules.md": "Rules",
  "memory/commitments.md": "Commitments",
  "memory/knowledge.md": "Knowledge",
};

export function memory(list: FileEntry[]): { known: FileEntry[]; other: FileEntry[] } {
  const known = Object.keys(memoryNames).flatMap((p) => list.filter((e) => e.path === p));
  return { known, other: list.filter((e) => !memoryNames[e.path]) };
}

export const daysLeft = (deletedMs: number, now = Date.now()) =>
  Math.max(1, 30 - Math.floor((now - deletedMs) / 86_400_000));
