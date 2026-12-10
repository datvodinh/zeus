import type { FileEntry } from "@app/protocol";
import { isDir } from "../../components/files/words.ts";

const byName = (a: FileEntry, b: FileEntry) =>
  a.name.localeCompare(b.name, undefined, { sensitivity: "base" });

const rank = (p: string) => (p === "outputs" ? 0 : p === "uploads" ? 1 : p === "memory" ? 3 : 2);

/** The root's folders: Outputs and Uploads first, yours A to Z, Memory last; Recently Deleted apart. */
export function rootFolders(list: FileEntry[]): FileEntry[] {
  return list
    .filter((e) => isDir(e) && e.path !== ".trash")
    .toSorted((a, b) => rank(a.path) - rank(b.path) || byName(a, b));
}

export const rootFiles = (list: FileEntry[]) => list.filter((e) => !isDir(e)).toSorted(byName);

/** A folder: its folders, then its files newest first, each conflict copy right under its original. */
export function ordered(list: FileEntry[]): FileEntry[] {
  const dirs = list.filter(isDir).toSorted(byName);
  const files = list.filter((e) => !isDir(e)).toSorted((a, b) => Number(b.modifiedMs - a.modifiedMs));
  const paths = new Set(files.map((f) => f.path));
  const out = [...dirs];
  for (const f of files) {
    if (f.conflictOf && paths.has(f.conflictOf)) continue;
    out.push(f, ...files.filter((x) => x.conflictOf === f.path));
  }
  return out;
}

/** Memory's three known files, named and in order, then the rest. */
export const memoryNames: Record<string, string> = {
  "memory/rules.md": "Rules",
  "memory/commitments.md": "Commitments",
  "memory/knowledge.md": "Knowledge",
};

export function memory(list: FileEntry[]): { known: FileEntry[]; other: FileEntry[] } {
  const known = Object.keys(memoryNames).flatMap((p) => list.filter((e) => e.path === p));
  return { known, other: list.filter((e) => !memoryNames[e.path]) };
}

/** Days left before a deleted file goes for good (30 after it was deleted), at least 1. */
export const daysLeft = (deletedMs: number, now = Date.now()) =>
  Math.max(1, 30 - Math.floor((now - deletedMs) / 86_400_000));
