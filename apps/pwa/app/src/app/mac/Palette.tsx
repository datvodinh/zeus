import { Icon } from "@app/ui";
import { useEffect, useState } from "react";
import { stateLine } from "../../components/thread/stateLine.ts";
import { useAllThreads, useProjects } from "../../hooks/useProjects.ts";
import { navigate } from "../../lib/router.ts";

interface Hit {
  id: string;
  title: string;
  sub: string;
  to: string;
  testId: string;
}

/**
 * Search as the Mac's Command K palette: a glass panel over the window, the field on top, then Threads and Projects.
 * Up and Down move, Return opens, Escape or a click outside closes.
 */
export function Palette({ onClose }: { onClose: () => void }) {
  const { projects } = useProjects();
  const threads = useAllThreads();
  const [q, setQ] = useState("");
  const [at, setAt] = useState(0);
  const k = q.trim().toLowerCase();
  const name = (id: string) => projects.find((p) => p.id === id)?.name ?? "";
  const groups: [string, Hit[]][] = [
    [
      "Threads",
      (k
        ? threads.filter((t) => t.title.toLowerCase().includes(k))
        : threads.toSorted((a, b) => b.updatedMs - a.updatedMs)
      )
        .slice(0, 8)
        .map((t) => ({
          id: t.id,
          title: t.title,
          sub: [name(t.project), stateLine(t)].filter(Boolean).join(" · "),
          to: `/t/${t.id}`,
          testId: "search-thread",
        })),
    ],
    [
      "Projects",
      projects
        .filter((p) => !k || p.name.toLowerCase().includes(k))
        .slice(0, 6)
        .map((p) => ({
          id: p.id,
          title: p.name,
          sub: p.repository,
          to: `/p/${p.id}`,
          testId: "search-project",
        })),
    ],
  ];
  const flat = groups.flatMap(([, hits]) => hits);
  const go = (h?: Hit) => {
    if (!h) return;
    onClose();
    navigate(h.to);
  };
  useEffect(() => setAt(0), [k]);
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [onClose]);
  let i = -1;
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
          {groups.map(([head, hits]) =>
            hits.length === 0 ? null : (
              <div key={head}>
                <div className="phead">{head}</div>
                {hits.map((h) => {
                  i += 1;
                  const n = i;
                  return (
                    <button
                      type="button"
                      key={h.id}
                      className={n === at ? "phit on" : "phit"}
                      onMouseEnter={() => setAt(n)}
                      onClick={() => go(h)}
                      data-testid={h.testId}
                    >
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
