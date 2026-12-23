import type { FileBy, FileEntry } from "@app/protocol";
import { when } from "../../lib/format.ts";

export function who(by?: FileBy): string {
  if (by?.kind === "human") return "You";
  if (by?.kind === "thread") return by.threadTitle || "A thread";
  return "Coordinator";
}

export function size(b: number): string {
  if (b < 1024) return `${b} B`;
  if (b < 1024 * 1024) return `${Math.round(b / 1024)} KB`;
  const mb = b / 1024 / 1024;
  return mb < 10 ? `${mb.toFixed(1)} MB` : `${Math.round(mb)} MB`;
}

const named: Record<string, string> = {
  "": "All Files",
  outputs: "Outputs",
  uploads: "Uploads",
  memory: "Memory",
  ".trash": "Recently Deleted",
};

export function folder(path: string): string {
  const top = path.split("/").find(Boolean) ?? "";
  return named[path] ?? (top === ".trash" ? "Recently Deleted" : (path.split("/").findLast(Boolean) ?? path));
}

export const parent = (path: string) => path.split("/").slice(0, -1).join("/");
export const base = (path: string) => path.split("/").at(-1) ?? path;

export function trail(path: string): string {
  const at = parent(path);
  return at.startsWith("uploads/") ? "Uploads" : folder(at);
}

export const line = (parts: string[]) => parts.filter(Boolean).join(", ");

export const isDir = (e: FileEntry) => e.kind === "dir";

export const madeBy = (e: FileEntry) => (e.conflictOf ? line(["Conflict copy", who(e.by)]) : who(e.by));

export const madeAt = (e: FileEntry, now = Date.now()) => when(Number(e.modifiedMs), now);

export const count = (n: number) => (n === 1 ? "1 file" : `${n} files`);

function link(what: string, project: string, path: string, version = 0): string {
  const q = new URLSearchParams({ path });
  if (version > 0) q.set("v", String(version));
  return `/v1/files/${encodeURIComponent(project)}/${what}?${q.toString()}`;
}

export const rawURL = (project: string, path: string, version = 0) => link("raw", project, path, version);
export const thumbURL = (project: string, path: string) => link("thumb", project, path);

export const readOnly = (e: { path: string; readOnly?: boolean }) =>
  !!e.readOnly || e.path === "README.md" || e.path === "memory" || e.path.startsWith("memory/");

export function download(project: string, path: string, version = 0) {
  const a = document.createElement("a");
  a.href = rawURL(project, path, version);
  a.download = base(path);
  a.click();
}
