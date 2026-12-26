import type { FileEntry } from "@app/protocol";
import { navigate } from "./router.ts";
import { store, useStore } from "./store.ts";

export interface FileOpen {
  project: string;
  path: string;
  version?: number;
  line?: number;
  entry?: FileEntry;
}

const opened = store<FileOpen | null>(null);

export const filePath = (project: string, path: string) =>
  `/p/${encodeURIComponent(project)}/file/${encodeURIComponent(path)}`;

export function openFile(f: FileOpen) {
  opened.set(f);
  navigate(filePath(f.project, f.path));
}

export function useOpenedFile(project: string, path: string): FileOpen | null {
  const f = useStore(opened);
  return f?.project === project && f.path === path ? f : null;
}
