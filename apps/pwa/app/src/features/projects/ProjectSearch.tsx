// The phone's one search, the field under the Projects title (`Features/Projects/ProjectsScreen.swift`, searchable).
import { Icon } from "@app/ui";
import { type ReactNode, useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useSearchHits } from "../../components/search/useSearchHits.ts";
import { stateLine } from "../../components/thread/stateLine.ts";
import { useAllThreads, useProjects } from "../../hooks/useProjects.ts";
import { openFile } from "../../lib/fileOpen.ts";
import { navigate } from "../../lib/router.ts";

/** The field, then what matches (projects by name, threads by title or goal, messages and files as the palette finds
 * them) in place of `children` while a query is
 * typed. `focus` puts the cursor in it, as `/search` does. */
export function ProjectSearch({ focus = false, children }: { focus?: boolean; children: ReactNode }) {
  const { projects } = useProjects();
  const threads = useAllThreads();
  const [q, setQ] = useState("");
  const k = q.trim().toLowerCase();
  const ps = k ? projects.filter((p) => p.name.toLowerCase().includes(k)) : [];
  const ts = k
    ? threads
        .filter((t) => t.title.toLowerCase().includes(k) || t.goal.toLowerCase().includes(k))
        .slice(0, 20)
    : [];
  const more = useSearchHits(q).filter(([head]) => head === "Messages" || head === "Files");
  return (
    <>
      <label className="row psearch" data-testid="project-search">
        <Icon name="search" size="s" />
        <input
          aria-label="Search"
          placeholder="Search"
          value={q}
          onChange={(e) => setQ(e.target.value)}
          autoFocus={focus}
        />
        {q && (
          <button type="button" aria-label="Clear Search" onClick={() => setQ("")}>
            <Icon name="x" size="xs" />
          </button>
        )}
      </label>
      {!k && children}
      {k && ps.length === 0 && ts.length === 0 && more.length === 0 && (
        <div className="empty-scene" data-testid="search-empty">
          <b>No results for “{q.trim()}”</b>
        </div>
      )}
      {ps.length > 0 && (
        <Grp head="Projects">
          {ps.map((p) => (
            <MCell key={p.id} label={p.name} onClick={() => navigate(`/p/${p.id}`)} testId="search-project" />
          ))}
        </Grp>
      )}
      {ts.length > 0 && (
        <Grp head="Threads">
          {ts.map((t) => (
            <MCell
              key={t.id}
              label={t.title}
              sub={projects.find((p) => p.id === t.project)?.name}
              value={stateLine(t)}
              onClick={() => navigate(`/t/${t.id}`)}
              testId="search-thread"
            />
          ))}
        </Grp>
      )}
      {more.map(([head, hits]) => (
        <Grp key={head} head={head}>
          {hits.map((h) => (
            <MCell
              key={h.id}
              label={h.title}
              sub={h.sub}
              onClick={() => (h.file ? openFile(h.file) : navigate(h.to ?? "/"))}
              testId={`search-${h.kind}`}
            />
          ))}
        </Grp>
      ))}
    </>
  );
}
