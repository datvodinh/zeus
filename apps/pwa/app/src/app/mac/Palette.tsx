import { Icon, type IconName } from "@app/ui";
import { useEffect, useState } from "react";
import type { Hit } from "../../components/search/hits.ts";
import { useSearchHits } from "../../components/search/useSearchHits.ts";
import { stateLine } from "../../components/thread/stateLine.ts";
import { useAllThreads, useProjects } from "../../hooks/useProjects.ts";
import { openFile } from "../../lib/fileOpen.ts";
import { navigate } from "../../lib/router.ts";

const glyph: Record<Hit["kind"], IconName> = {
  project: "folder",
  thread: "chat",
  message: "reply",
  file: "doc",
};

/** The Command K palette: with nothing typed, the newest threads and every project; typed, MacPaletteHits' groups.
 * A result is one row with its kind's glyph. Up and Down move, Return opens, Escape or a click outside closes. */
export function Palette({ onClose }: { onClose: () => void }) {
  const { projects } = useProjects();
  const threads = useAllThreads();
  const [q, setQ] = useState("");
  const [at, setAt] = useState(0);
  const k = q.trim().toLowerCase();
  const found = useSearchHits(q);
  const name = (id: string) => projects.find((p) => p.id === id)?.name ?? "";
  const groups: [string, Hit[]][] = k
    ? found
    : [
        [
          "Threads",
          threads
            .toSorted((a, b) => b.updatedMs - a.updatedMs)
            .slice(0, 8)
            .map((t) => ({
              id: `t:${t.id}`,
              kind: "thread",
              title: t.title,
              sub: [name(t.project), stateLine(t)].filter(Boolean).join(" · "),
              to: `/t/${t.id}`,
            })),
        ],
        [
          "Projects",
          projects.slice(0, 6).map((p) => ({
            id: `p:${p.id}`,
            kind: "project",
            title: p.name,
            sub: p.repository,
            to: `/p/${p.id}`,
          })),
        ],
      ];
  const flat = groups.flatMap(([, hits]) => hits);
  const go = (h?: Hit) => {
    if (!h) return;
    onClose();
    if (h.file) openFile(h.file);
    else if (h.to) navigate(h.to);
  };
  useEffect(() => setAt(0), [k]);
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [onClose]);
  const starts = groups.map((_, g) => groups.slice(0, g).reduce((n, [, hits]) => n + hits.length, 0));
  return (
    <div className="palette-wrap" onMouseDown={onClose} data-testid="palette">
      <div className="palette glass-panel" onMouseDown={(e) => e.stopPropagation()} data-testid="search">
        <label className="pfield">
          <Icon name="search" />
          <input
            aria-label="Search"
            placeholder="Search"
            value={q}
            autoFocus
            onChange={(e) => setQ(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "ArrowDown") {
                e.preventDefault();
                setAt((n) => Math.min(n + 1, flat.length - 1));
              } else if (e.key === "ArrowUp") {
                e.preventDefault();
                setAt((n) => Math.max(n - 1, 0));
              } else if (e.key === "Enter") go(flat[at]);
            }}
          />
        </label>
        <div className="phits">
          {groups.map(([head, hits], g) =>
            hits.length === 0 ? null : (
              <div key={head}>
                <div className="phead">{head}</div>
                {hits.map((h, j) => {
                  const n = (starts[g] ?? 0) + j;
                  return (
                    <button
                      type="button"
                      key={h.id}
                      className={n === at ? "phit on" : "phit"}
                      onMouseEnter={() => setAt(n)}
                      onClick={() => go(h)}
                      data-testid={`search-${h.kind}`}
                    >
                      <Icon name={glyph[h.kind]} size="s" />
                      <b>{h.title}</b>
                      {h.sub && <small>{h.sub}</small>}
                    </button>
                  );
                })}
              </div>
            ),
          )}
          {k && flat.length === 0 && <p className="pnone">No results for “{q}”</p>}
        </div>
      </div>
    </div>
  );
}
