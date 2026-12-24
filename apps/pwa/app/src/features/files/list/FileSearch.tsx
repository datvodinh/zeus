import type { FileLine, FileSearchResult } from "@app/protocol";
import { type ReactNode, useEffect, useState } from "react";
import { PlainRow } from "../../../components/files/FileCard.tsx";
import { base, line, trail } from "../../../components/files/words.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { openFile } from "../../../lib/fileOpen.ts";
import { Entry } from "./Entry.tsx";

export function snippet(l: Pick<FileLine, "snippet" | "ranges">): ReactNode[] {
  const out: ReactNode[] = [];
  let at = 0;
  for (const r of l.ranges.toSorted((a, b) => a.start - b.start)) {
    if (r.start < at) continue;
    if (r.start > at) out.push(l.snippet.slice(at, r.start));
    out.push(
      <b key={r.start} className="hit">
        {l.snippet.slice(r.start, r.end)}
      </b>,
    );
    at = r.end;
  }
  if (at < l.snippet.length) out.push(l.snippet.slice(at));
  return out;
}

export function FileSearch({ project, q }: { project: string; q: string }) {
  const c = useClient();
  const [got, setGot] = useState<FileSearchResult | null>(null);
  useEffect(() => {
    let live = true;
    const t = setTimeout(() => {
      c.call("filesSearch", { project, query: q, limit: 20 }, "fileSearch")
        .then((r) => live && setGot(r))
        .catch(() => live && setGot(null));
    }, 200);
    return () => {
      live = false;
      clearTimeout(t);
    };
  }, [c, project, q]);
  if (!got) return null;
  if (!got.names.length && !got.lines.length)
    return (
      <p className="t-sub t2 nohits" data-testid="files-none">
        Nothing for “{q}”
      </p>
    );
  return (
    <div className="bare" data-testid="file-search">
      {got.names.map((e) => (
        <Entry key={e.path} project={project} e={e} as="row" line={trail(e.path)} testId="search-file" />
      ))}
      {got.lines.length > 0 && <h2 className="sec">Inside files</h2>}
      {got.lines.map((l) => (
        <PlainRow
          key={`${l.path}:${l.line}`}
          name={line([base(l.path), `line ${l.line}`])}
          line={snippet(l)}
          onClick={() => openFile({ project, path: l.path, line: l.line })}
          testId="search-file-line"
          path={l.path}
        />
      ))}
    </div>
  );
}
