import type { FileEntry } from "@app/protocol";
import { useSyncExternalStore } from "react";

/** A file to open over the window: its project and path, an earlier version, the line search found, and its entry
 * when the list that opened it had one (the Apple apps' FileOpen). */
export interface FileOpen {
  project: string;
  path: string;
  version?: number;
  line?: number;
  entry?: FileEntry;
}

let open: FileOpen | null = null;
const listeners = new Set<() => void>();

function tell() {
  for (const f of listeners) f();
}

/** Opens the viewer from anywhere: Files, search, a file in the chat. */
export function openFile(f: FileOpen) {
  open = f;
  tell();
}

export function closeFile() {
  if (!open) return;
  open = null;
  tell();
}

export function useOpenFile(): FileOpen | null {
  return useSyncExternalStore(
    (f) => {
      listeners.add(f);
      return () => listeners.delete(f);
    },
    () => open,
  );
}
