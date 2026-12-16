import { useSyncExternalStore } from "react";

// The newest version of each artifact this browser has opened, so a card can mark one that changed since.
const key = "artifacts-seen";
const listeners = new Set<() => void>();
let kept: string | null | undefined;
let seen: Record<string, number> = {};

function stored(): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function read(): Record<string, number> {
  const now = stored();
  if (now === kept) return seen;
  kept = now;
  try {
    const v: unknown = JSON.parse(now ?? "{}");
    seen = v && typeof v === "object" ? (v as Record<string, number>) : {};
  } catch {
    seen = {};
  }
  return seen;
}

const id = (project: string, name: string) => `${project}/${name}`;

/** Remembers that a version was opened here. */
export function markSeen(project: string, name: string, version: number): void {
  const all = read();
  if ((all[id(project, name)] ?? 0) >= version) return;
  seen = { ...all, [id(project, name)]: version };
  try {
    const text = JSON.stringify(seen);
    localStorage.setItem(key, text);
    kept = text;
  } catch {
    // A browser that keeps nothing still marks it for this visit.
  }
  for (const f of listeners) f();
}

/** Whether a version is newer than any this browser opened. */
export function useUnseen(): (a: { project: string; name: string; version: number }) => boolean {
  const all = useSyncExternalStore((f) => {
    listeners.add(f);
    return () => listeners.delete(f);
  }, read);
  return (a) => (all[id(a.project, a.name)] ?? 0) < a.version;
}
