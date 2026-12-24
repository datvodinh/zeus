import { store, useStore } from "../../lib/store.ts";

// The newest version of each artifact this browser has opened, so a card can mark one that changed since.
const key = "artifacts-seen";

function stored(): Record<string, number> {
  try {
    const v: unknown = JSON.parse(localStorage.getItem(key) ?? "{}");
    return v && typeof v === "object" ? (v as Record<string, number>) : {};
  } catch {
    return {};
  }
}

const seen = store(stored());

window.addEventListener("storage", (e) => {
  if (e.key === key) seen.set(stored());
});

const id = (project: string, name: string) => `${project}/${name}`;

/** Remembers that a version was opened here. */
export function markSeen(project: string, name: string, version: number): void {
  const all = seen.get();
  if ((all[id(project, name)] ?? 0) >= version) return;
  const next = { ...all, [id(project, name)]: version };
  seen.set(next);
  try {
    localStorage.setItem(key, JSON.stringify(next));
  } catch {
    // A browser that keeps nothing still marks it for this visit.
  }
}

/** Whether a version is newer than any this browser opened. */
export function useUnseen(): (a: { project: string; name: string; version: number }) => boolean {
  const all = useStore(seen);
  return (a) => (all[id(a.project, a.name)] ?? 0) < a.version;
}
