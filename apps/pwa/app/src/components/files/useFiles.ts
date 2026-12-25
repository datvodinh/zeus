import type { Client } from "@app/client";
import type { FileEntry } from "@app/protocol";
import { useEffect, useMemo } from "react";
import { type Loaded, useClient, useLoad } from "../../hooks/useClient.ts";
import { useLater } from "../../lib/later.ts";
import { removal } from "./removing.ts";

export interface FilesQuery {
  prefix?: string;
  recursive?: boolean;
  order?: string;
  limit?: number;
}

export const newest: FilesQuery = { recursive: true, order: "modified_desc", limit: 60 };

const none: FileEntry[] = [];

export const listFiles = (c: Client, project: string, q: FilesQuery) =>
  c.call("filesList", { project, ...q }, "files").then((r) => r.files);

export function useLiveFiles(project: string, q?: FilesQuery): Loaded<FileEntry[]> {
  const c = useClient();
  const out = useLater();
  const key = q ? `files:${project} ${JSON.stringify(q)}` : "";
  const load = (x: Client) => (q ? listFiles(x, project, q) : Promise.resolve(none));
  const { data: all, reload, ...rest } = useLoad(load, [key], key);
  const stream = `files:${project}`;
  useEffect(() => c.watch([stream]), [c, stream]);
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
  const data = useMemo(
    () => (key ? all?.filter((e) => !out.has(removal(project, e))) : none),
    [key, all, out, project],
  );
  return { data, reload, ...rest };
}

export const inGit = (projects: { id: string; repository: string }[], project: string) =>
  !!projects.find((p) => p.id === project)?.repository;
