import type { FileLine, FileSearchResult } from "@app/protocol";
import { FileIcon, fileGlyph, Icon } from "@app/ui";
import { type ReactNode, useEffect, useState } from "react";
import { FileRow } from "../../components/files/FileRow.tsx";
import { base, line, trail } from "../../components/files/words.ts";
import { useClient } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { openFile } from "../../lib/fileOpen.ts";

/** A line's snippet with its matches in bold. */
export function snippet(l: Pick<FileLine, "snippet" | "ranges">): ReactNode[] {
  const out: ReactNode[] = [];
  let at = 0;
  for (const r of l.ranges.toSorted((a, b) => a.start - b.start)) {
    if (r.start < at) continue;
    if (r.start > at) out.push(l.snippet.slice(at, r.start));
    out.push(<b key={r.start}>{l.snippet.slice(r.start, r.end)}</b>);
    at = r.end;
  }
  if (at < l.snippet.length) out.push(l.snippet.slice(at));
  return out;
}

// Copies Covers.swift's SearchResults with a token: backspacing the project's token searches every project.
export function FileSearch({ project, onClose }: { project: string; onClose: () => void }) {
  const c = useClient();
  const { projects } = useProjects();
  const [q, setQ] = useState("");
  const [token, setToken] = useState(true);
  const [got, setGot] = useState<FileSearchResult | null>(null);
  const k = q.trim();
  const scope = token ? project : "";
  useEffect(() => {
    setGot(null);
    if (!k) return;
    let live = true;
    const t = setTimeout(() => {
      c.call("filesSearch", { project: scope, query: k, limit: 20 }, "fileSearch")
        .then((r) => live && setGot(r))
        .catch(() => live && setGot(null));
    }, 250);
    return () => {
      live = false;
      clearTimeout(t);
    };
  }, [c, scope, k]);
  const nameOf = (id: string) => projects.find((p) => p.id === id)?.name ?? "";
  const where = (p: string, path: string) => (token ? trail(path) : line([nameOf(p), trail(path)]));
  const names = got?.names ?? [];
  const lines = got?.lines ?? [];
  return (
    <div className="col fsearch" data-testid="file-search">
      <div className="row fsfield">
        <Icon name="search" size="s" />
        {token && (
          <span className="ftoken" data-testid="search-token">
            {nameOf(project)}
          </span>
        )}
        <input
          aria-label="Search"
          placeholder="Search"
          value={q}
          autoFocus
          onChange={(e) => setQ(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Backspace" && !q && token) setToken(false);
            if (e.key === "Escape") onClose();
          }}
        />
        <button type="button" className="fscancel" onClick={onClose} data-testid="search-cancel">
          Cancel
        </button>
      </div>
      {got && !names.length && !lines.length && <p className="fempty">No results for “{k}”</p>}
      {names.length > 0 && (
        <div>
          <div className="mh">File names</div>
          <div className="fgrp">
            {names.map((e) => {
              const p = token ? project : e.project;
              return (
                <FileRow
                  key={`${p}:${e.path}`}
                  project={p}
                  entry={e}
                  sub={where(p, e.path)}
                  testId="search-file"
                  onClick={() => openFile({ project: p, path: e.path, entry: e })}
                />
              );
            })}
          </div>
        </div>
      )}
      {lines.length > 0 && (
        <div>
          <div className="mh">Inside files</div>
          <div className="fgrp">
            {lines.map((l) => {
              const p = token ? project : l.project;
              return (
                <button
                  type="button"
                  key={`${p}:${l.path}:${l.line}`}
                  className="frow fline"
                  onClick={() => openFile({ project: p, path: l.path, line: l.line })}
                  data-testid="search-file-line"
                >
                  <FileIcon glyph={fileGlyph(l.path)} />
                  <span className="ftext">
                    <span className="fname">{base(l.path)}</span>
                    <span className="fsub">{line([where(p, l.path), `line ${l.line}`])}</span>
                    <span className="fsnip l2">{snippet(l)}</span>
                  </span>
                </button>
              );
            })}
          </div>
        </div>
      )}
    </div>
  );
}
