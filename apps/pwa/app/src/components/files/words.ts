// Files' words and links, as the Apple apps write them (Files.swift, FileWords and FileLink).
import type { FileBy, FileEntry } from "@app/protocol";

export function who(by?: FileBy): string {
  if (by?.kind === "human") return "You";
  if (by?.kind === "thread") return by.threadTitle || "A thread";
  return "Coordinator";
}

const day = (x: Date) => `${x.getFullYear()}-${x.getMonth()}-${x.getDate()}`;

/** 24-hour "10:06" today, "Yesterday", or "Nov 24". */
export function when(ms: number, now = Date.now()): string {
  if (ms <= 0) return "";
  const d = new Date(ms);
  const n = new Date(now);
  if (day(d) === day(n)) {
    return `${String(d.getHours()).padStart(2, "0")}:${String(d.getMinutes()).padStart(2, "0")}`;
  }
  const y = new Date(now);
  y.setDate(y.getDate() - 1);
  if (day(d) === day(y)) return "Yesterday";
  return d.toLocaleDateString("en-US", { month: "short", day: "numeric" });
}

export function size(b: number): string {
  if (b < 1024) return `${b} B`;
  if (b < 1024 * 1024) return `${Math.round(b / 1024)} KB`;
  const mb = b / 1024 / 1024;
  return mb < 10 ? `${mb.toFixed(1)} MB` : `${Math.round(mb)} MB`;
}

/** A folder as the apps name it: Outputs, Uploads, Memory, Recently Deleted, Root, or its own name. */
export function folder(path: string): string {
  const top = path.split("/").find(Boolean) ?? "";
  if (top === "") return "Root";
  if (top === "outputs") return "Outputs";
  if (top === "uploads") return "Uploads";
  if (top === "memory") return "Memory";
  if (top === ".trash") return "Recently Deleted";
  return path.split("/").findLast(Boolean) ?? path;
}

export const parent = (path: string) => path.split("/").slice(0, -1).join("/");
export const base = (path: string) => path.split("/").at(-1) ?? path;

/** "Memory › Knowledge": the folders above a file. */
export function trail(path: string): string {
  const parts = parent(path).split("/").filter(Boolean);
  if (!parts.length) return "Root";
  let out = [
    folder(parts[0] as string),
    ...parts.slice(1).map((p) => p.charAt(0).toUpperCase() + p.slice(1)),
  ];
  if (parts[0] === "uploads" && out.length > 1) out = [out[0] as string];
  return out.join(" › ");
}

/** Words joined by " · ", the empty ones left out. */
export const line = (parts: string[]) => parts.filter(Boolean).join(" · ");

export const isDir = (e: FileEntry) => e.kind === "dir";

/** The line under a file's name: who, when and its size; "Conflict copy · who · when" for a conflict copy. */
export function fileSub(e: FileEntry, now = Date.now()): string {
  const w = when(Number(e.modifiedMs), now);
  if (e.conflictOf) return line(["Conflict copy", who(e.by), w]);
  return line([who(e.by), w, size(Number(e.size))]);
}

function link(what: string, project: string, path: string, version = 0): string {
  const q = new URLSearchParams({ path });
  if (version > 0) q.set("v", String(version));
  return `/v1/files/${encodeURIComponent(project)}/${what}?${q.toString()}`;
}

export const rawURL = (project: string, path: string, version = 0) => link("raw", project, path, version);
export const thumbURL = (project: string, path: string) => link("thumb", project, path);

/** A path is read only when the broker renders it: Memory and the README. */
export const readOnly = (e: { path: string; readOnly?: boolean }) =>
  !!e.readOnly || e.path === "README.md" || e.path === "memory" || e.path.startsWith("memory/");
