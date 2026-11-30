import { useState } from "react";
import { Gb } from "../../components/chrome/Gb.tsx";
import { Mg } from "../../components/chrome/Mg.tsx";
import { PhoneTabs } from "../../components/chrome/PhoneTabs.tsx";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { ThreadMiniCard } from "../../components/thread/ThreadMiniCard.tsx";
import { useView } from "../../hooks/useClient.ts";
import { useWide } from "../../hooks/useWide.ts";
import { navigate } from "../../lib/router.ts";

const filters = ["All", "Working", "Done"] as const;

// Threads: card grid with live faces and state, filtered All / Working / Done.
export function ThreadsScreen({ project }: { project: string }) {
  const wide = useWide();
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
    .toSorted((a, b) => (order[a.state] ?? 9) - (order[b.state] ?? 9) || b.updatedMs - a.updatedMs);
  return (
    <>
      <Tbar
        title={wide ? "Threads" : ""}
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
              <Mg
                items={filters.map((x) => ({
                  label: x,
                  show: true,
                  on: f === x,
                  onClick: () => setF(x),
                  testId: `filter-${x.toLowerCase()}`,
                }))}
              />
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
