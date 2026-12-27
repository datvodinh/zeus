import type { FileSearchResult } from "@app/protocol";
import { useEffect, useState } from "react";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useAllThreads, useProjects } from "../../hooks/useProjects.ts";
import { toast } from "../../lib/toast.ts";
import { because } from "../../lib/why.ts";
import { type Hit, searchHits } from "./hits.ts";

/** The hits for a query, with files from `files.search` over every project once typing pauses. */
export function useSearchHits(q: string): [string, Hit[]][] {
  const c = useClient();
  const { projects } = useProjects();
  const threads = useAllThreads();
  const chats = useView(
    projects.map((p) => `chat:${p.id}`),
    (c) => projects.map((p) => c.core.chat(p.id)),
  );
  const [files, setFiles] = useState<FileSearchResult | null>(null);
  const k = q.trim();
  useEffect(() => {
    setFiles(null);
    if (!k) return;
    let live = true;
    const t = setTimeout(() => {
      c.call("filesSearch", { project: "", query: k, limit: 20 }, "fileSearch")
        .then((r) => live && setFiles(r))
        .catch((e: Error) => {
          if (!live) return;
          setFiles(null);
          toast(because("Couldn’t search the files", e));
        });
    }, 250);
    return () => {
      live = false;
      clearTimeout(t);
    };
  }, [c, k]);
  return searchHits(k, { projects, threads, chats, files });
}
