import type { Client } from "@app/client";
import { toast } from "../../lib/toast.ts";

export async function removeFile(c: Client, project: string, path: string, git: boolean): Promise<boolean> {
  try {
    await c.request("fileDelete", { project, path });
  } catch (e) {
    toast((e as Error).message);
    return false;
  }
  if (git) toast("Deleted");
  else toast("Deleted", "Undo", () => void restoreFile(c, project, path));
  return true;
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
