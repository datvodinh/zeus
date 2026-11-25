// Threads: card grid with live faces and state, filtered All / Working / Done.
import { useState } from "react";
import { useProjects } from "../ctx.tsx";
import { FilterMenu, Gb, ProjectTabs, SearchField, Seg, Tbar } from "../kit.tsx";
import { navigate, useView, useWide } from "../lib.tsx";
import { ThreadMiniCard } from "./chat.tsx";

const filters = ["All", "Working", "Done"] as const;

export function ThreadsScreen({ project }: { project: string }) {
  const wide = useWide();
  const { projects } = useProjects();
  const name = projects.find((x) => x.id === project)?.name ?? "";
  const threads = useView([`chat:${project}`], (c) => c.core.threads(project));
  const [f, setF] = useState<(typeof filters)[number]>("All");
  const [q, setQ] = useState("");
  const order = { needs_you: 0, working: 1, paused: 2, review_ready: 3, failed: 4, done: 5 } as Record<
    string,
    number
  >;
  const list = threads
    .filter((t) => (f === "All" ? true : f === "Working" ? t.state !== "done" : t.state === "done"))
    .filter((t) => t.title.toLowerCase().includes(q.toLowerCase()))
    .sort((a, b) => (order[a.state] ?? 9) - (order[b.state] ?? 9) || b.updatedMs - a.updatedMs);
  return (
    <>
      <Tbar
        title={wide ? name : ""}
        center={wide && <ProjectTabs project={project} on="Threads" />}
        left={
          !wide && (
            <>
              <Gb icon="x" label="Close" onClick={() => navigate(`/p/${project}`)} />
              <PhoneTabs project={project} on="Threads" />
            </>
          )
        }
        right={
          wide && (
            <>
              <FilterMenu options={filters} value={f} onChange={setF} />
              <SearchField value={q} onChange={setQ} />
            </>
          )
        }
      />
      <div className="mgridc" data-testid="threads-grid">
        {list.map((t) => (
          <ThreadMiniCard key={t.id} t={t} />
        ))}
      </div>
    </>
  );
}

/** Phone: Threads and Schedules are two tabs of one sheet over the chat (iPhone board). */
export function PhoneTabs({ project, on }: { project: string; on: "Threads" | "Schedules" }) {
  return (
    <span style={{ display: "inline-block", width: 210 }}>
      <Seg
        options={["Threads", "Schedules"] as const}
        value={on}
        onChange={(v) => navigate(`/p/${project}/${v.toLowerCase()}`, true)}
      />
    </span>
  );
}
