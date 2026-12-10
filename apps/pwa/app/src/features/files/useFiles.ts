import type { Client } from "@app/client";
import type { FileEntry } from "@app/protocol";
import { useEffect } from "react";
import { useClient, useLoad } from "../../hooks/useClient.ts";

/** A request over the project's files, loaded again whenever a file changes (`files:<project>`). */
export function useLiveFiles(
  project: string,
  load: (c: Client) => Promise<FileEntry[]>,
  deps: unknown[],
): { data: FileEntry[] | undefined; error: string; reload: () => void } {
  const c = useClient();
  const r = useLoad(load, [project, ...deps]);
  const stream = `files:${project}`;
  useEffect(() => c.watch([stream]), [c, stream]);
  const { reload } = r;
  useEffect(() => {
    let t: ReturnType<typeof setTimeout> | undefined;
    // A replay or a move arrives as a burst of events: one load for the lot.
    const off = c.onChange((s) => {
      if (s !== stream) return;
      clearTimeout(t);
      t = setTimeout(reload, 120);
    });
    return () => {
      off();
      clearTimeout(t);
    };
  }, [c, stream, reload]);
  return r;
}

/** One folder of the project, or every file under it. */
export const listFiles = (
  c: Client,
  project: string,
  q: { prefix?: string; recursive?: boolean; order?: string; limit?: number },
) => c.call("filesList", { project, ...q }, "files").then((r) => r.files);
