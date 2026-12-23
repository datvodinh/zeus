import type { Client } from "@app/client";
import type { FileEntry } from "@app/protocol";
import { useEffect, useMemo } from "react";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { useLater } from "../../lib/later.ts";
import { removal } from "./removing.ts";

export function useLiveFiles(
  project: string,
  load: (c: Client) => Promise<FileEntry[]>,
  deps: unknown[],
): { data: FileEntry[] | undefined; error: string; reload: () => void } {
  const c = useClient();
  const out = useLater();
  const r = useLoad(load, [project, ...deps]);
  const stream = `files:${project}`;
  useEffect(() => c.watch([stream]), [c, stream]);
  const { data: all, error, reload } = r;
  useEffect(() => {
    let t: ReturnType<typeof setTimeout> | undefined;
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
  const going = (all ?? []).filter((e) => out(removal(project, e))).map((e) => e.path);
  const gone = going.join("\n");
  const data = useMemo(() => {
    const paths = new Set(gone.split("\n"));
    return gone ? all?.filter((e) => !paths.has(e.path)) : all;
  }, [all, gone]);
  return { data, error, reload };
}

export const listFiles = (
  c: Client,
  project: string,
  q: { prefix?: string; recursive?: boolean; order?: string; limit?: number },
) => c.call("filesList", { project, ...q }, "files").then((r) => r.files);

export const inGit = (projects: { id: string; repository: string }[], project: string) =>
  !!projects.find((p) => p.id === project)?.repository;
