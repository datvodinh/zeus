import { deskNow } from "@app/ui";
import { useSyncExternalStore } from "react";
import { navigate } from "./router.ts";

let open = "";
const listeners = new Set<() => void>();

function tell() {
  for (const f of listeners) f();
}

export function openProjectSettings(project: string) {
  if (!deskNow()) return navigate(`/p/${project}/settings`);
  if (open === project) return closeProjectSettings();
  open = project;
  if (!`${location.pathname}/`.startsWith(`/p/${project}/`)) navigate(`/p/${project}`);
  tell();
}

export function closeProjectSettings() {
  if (!open) return;
  open = "";
  tell();
}

export const projectSettingsOpen = (): string => open;

export function useProjectSettings(): string {
  return useSyncExternalStore((f) => {
    listeners.add(f);
    return () => listeners.delete(f);
  }, projectSettingsOpen);
}
