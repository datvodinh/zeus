import type { ArtifactVm } from "@app/client";
import type { FileLine, FileSearchResult } from "@app/protocol";
import { type ReactNode, useEffect, useState } from "react";
import { ArtifactItem } from "../../../components/artifacts/index.ts";
import { FileRow } from "../../../components/files/FileRow.tsx";
import { iconOf } from "../../../components/files/kind.ts";
import { base, line, trail } from "../../../components/files/words.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { openFile } from "../../../lib/fileOpen.ts";
import { because } from "../../../lib/why.ts";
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

export function FileSearch({
  project,
  q,
  artifacts,
}: {
  project: string;
  q: string;
  artifacts: ArtifactVm[];
}) {
  const c = useClient();
  const [got, setGot] = useState<FileSearchResult | null>(null);
  const [err, setErr] = useState("");
  useEffect(() => {
    let live = true;
    const t = setTimeout(() => {
      c.call("filesSearch", { project, query: q, limit: 20 }, "fileSearch")
        .then((r) => {
          if (!live) return;
          setGot(r);
          setErr("");
        })
        .catch((e: Error) => {
          if (!live) return;
          setGot(null);
          setErr(because("Couldn’t search the files", e));
        });
    }, 200);
    return () => {
      live = false;
      clearTimeout(t);
    };
  }, [c, project, q]);
  if (err)
    return (
      <p className="t-sub red" role="alert" data-testid="files-search-failed">
        {err}
      </p>
    );
  if (!got) return null;
  const named = artifacts.filter((a) => a.title.toLowerCase().includes(q.toLowerCase()));
  if (!named.length && !got.names.length && !got.lines.length)
    return (
      <p className="t-sub t2 nohits" data-testid="files-none">
        Nothing for “{q}”
      </p>
    );
  return (
    <div className="bare" data-testid="file-search">
      {named.map((a) => (
        <ArtifactItem key={a.name} a={a} />
      ))}
      {got.names.map((e) => (
        <Entry key={e.path} project={project} e={e} line={trail(e.path)} testId="search-file" />
      ))}
      {got.lines.length > 0 && <h2 className="sec">Inside files</h2>}
      {got.lines.map((l) => (
        <FileRow
          key={`${l.path}:${l.line}`}
          icon={iconOf(l.path)}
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
