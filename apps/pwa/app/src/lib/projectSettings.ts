import { useSyncExternalStore } from "react";

let open = "";
const listeners = new Set<() => void>();

function tell() {
  for (const f of listeners) f();
}

/** Opens a project's Settings over the window, from the chat's capsule (the Apple apps' ProjectSettingsSheet). */
export function openProjectSettings(project: string) {
  open = project;
  tell();
}

export function closeProjectSettings() {
  if (!open) return;
  open = "";
  tell();
}

/** The project whose Settings are open, or "". */
export function projectSettingsOpen(): string {
  return open;
}

export function useProjectSettings(): string {
  return useSyncExternalStore((f) => {
    listeners.add(f);
    return () => listeners.delete(f);
  }, projectSettingsOpen);
}
