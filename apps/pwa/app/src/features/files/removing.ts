import type { Client } from "@app/client";
import type { FileEntry } from "@app/protocol";
import { later } from "../../lib/later.ts";
import { toast } from "../../lib/toast.ts";

export const removal = (project: string, e: FileEntry) => `file:${project}/${e.path}@${e.modifiedMs}`;

export function removeFile(c: Client, project: string, e: FileEntry) {
  later(removal(project, e), "Deleted", () => c.request("fileDelete", { project, path: e.path }));
}

export async function restoreFile(c: Client, project: string, path: string): Promise<boolean> {
  try {
    await c.call("fileRestore", { project, path }, "file");
    return true;
  } catch (e) {
    toast((e as Error).message);
    return false;
  }
}
