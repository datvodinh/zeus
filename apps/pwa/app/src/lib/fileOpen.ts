import type { FileEntry } from "@app/protocol";
import { useSyncExternalStore } from "react";
import { navigate } from "./router.ts";

export interface FileOpen {
  project: string;
  path: string;
  version?: number;
  line?: number;
  entry?: FileEntry;
}

let opened: FileOpen | null = null;
const listeners = new Set<() => void>();

export const filePath = (project: string, path: string) =>
  `/p/${encodeURIComponent(project)}/file/${encodeURIComponent(path)}`;

export function openFile(f: FileOpen) {
  opened = f;
  for (const tell of listeners) tell();
  navigate(filePath(f.project, f.path));
}

export function useOpenedFile(project: string, path: string): FileOpen | null {
  const f = useSyncExternalStore(
    (tell) => {
      listeners.add(tell);
      return () => listeners.delete(tell);
    },
    () => opened,
  );
  return f?.project === project && f.path === path ? f : null;
}
