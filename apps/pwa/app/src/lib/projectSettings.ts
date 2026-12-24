import { deskNow } from "@app/ui";
import { navigate } from "./router.ts";
import { store, useStore } from "./store.ts";

const open = store("");

export function openProjectSettings(project: string) {
  if (!deskNow()) return navigate(`/p/${project}/settings`);
  if (open.get() === project) return closeProjectSettings();
  if (!`${location.pathname}/`.startsWith(`/p/${project}/`)) navigate(`/p/${project}`);
  open.set(project);
}

export const closeProjectSettings = () => open.set("");

export const projectSettingsOpen = open.get;

export const useProjectSettings = (): string => useStore(open);
