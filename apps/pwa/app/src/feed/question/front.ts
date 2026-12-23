import { useSyncExternalStore } from "react";

const front = new Map<string, string>();
const listeners = new Set<() => void>();

export function setFront(project: string, question: string | undefined) {
  if (front.get(project) === question) return;
  if (question) front.set(project, question);
  else front.delete(project);
  for (const f of listeners) f();
}

export function useFront(project: string): string | undefined {
  return useSyncExternalStore(
    (f) => {
      listeners.add(f);
      return () => listeners.delete(f);
    },
    () => front.get(project),
  );
}
