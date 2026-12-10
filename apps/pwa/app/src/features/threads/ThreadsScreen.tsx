import type { ThreadVm } from "@app/client";
import { type ReactNode, useState } from "react";
import { Gb } from "../../components/chrome/Gb.tsx";
import { PhoneTabs } from "../../components/chrome/PhoneTabs.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { Mochi } from "../../components/mochi/Mochi.tsx";
import { Mark, markOf } from "../../components/thread/Mark.tsx";
import { PlanLine } from "../../components/thread/PlanLine.tsx";
import { stateLine } from "../../components/thread/stateLine.ts";
import { useView } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";

const finished = (t: ThreadVm) => t.state === "done" || t.state === "review_ready";

/** "15:18" today, "Mon" within a week, "Nov 12" before. */
function when(ms: number): string {
  if (!ms) return "";
  const d = new Date(ms);
  const now = new Date();
  if (d.toDateString() === now.toDateString())
    return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hour12: false });
  if (now.getTime() - ms < 6 * 86_400_000) return d.toLocaleDateString([], { weekday: "short" });
  return d.toLocaleDateString([], { month: "short", day: "numeric" });
}

function Row({ t, line, strong }: { t: ThreadVm; line: ReactNode; strong?: boolean }) {
  return (
    <button type="button" className="ovrow" onClick={() => navigate(`/t/${t.id}`)} data-testid="thread-card">
      <span className="ovmark">
        <Mark kind={markOf(t)} />
      </span>
      <span className="ovtext">
        <span className="ovtop">
          <b>{t.title}</b>
          <span className="ovtime">{when(t.updatedMs)}</span>
        </span>
        {line && <span className={strong ? "ovline strong" : "ovline"}>{line}</span>}
      </span>
    </button>
  );
}

function Label({ title, count }: { title: string; count?: number }) {
  return (
    <div className="ovlabel">
      {title}
      {count ? <span> · {count}</span> : null}
    </div>
  );
}

/**
 * The Overview's Threads tab (design system v2.1, as the iPhone and the Mac draw it): Needs you, Working, then the
 * latest five of Done and "N more". Text rows: the state's shape, the title and the time, the line under it.
 */
export function ThreadsScreen({ project }: { project: string }) {
  const chat = useView([`chat:${project}`], (c) => c.core.chat(project));
  const [more, setMore] = useState(false);
  const ts = chat.threads.toSorted((a, b) => b.updatedMs - a.updatedMs);
  const asked = new Map(
    chat.items.flatMap((i) =>
      i.type === "question" && i.question.state === "open" && i.question.thread
        ? [[i.question.thread, i.question] as const]
        : [],
    ),
  );
  const asking = ts.filter((t) => t.state === "needs_you" || t.state === "failed" || asked.has(t.id));
  const done = ts.filter((t) => finished(t) && !asking.includes(t));
  const working = ts.filter((t) => !asking.includes(t) && !done.includes(t));
  const asks = (t: ThreadVm) => {
    const q = asked.get(t.id);
    const prompt = q?.items[0]?.prompt;
    if (!q || !prompt) return stateLine(t);
    return q.from === "policy" ? `Allow “${prompt}”?` : prompt;
  };
  return (
    <>
      <Tbar
        title=""
        left={
          <>
            <Gb icon="x" label="Close" onClick={() => navigate(`/p/${project}`)} />
            <PhoneTabs project={project} on="Threads" />
          </>
        }
        right={
          <Gb
            icon="plus"
            label="New thread"
            onClick={() => navigate(`/p/${project}/threads/new`)}
            testId="new-thread"
          />
        }
      />
      <div className="ovlist" data-testid="threads-grid">
        {chat.loaded && ts.length === 0 && (
          <div className="empty-scene" data-testid="threads-empty">
            <Mochi state="idle" size={160} />
            <b>No threads yet</b>
          </div>
        )}
        {asking.length > 0 && (
          <>
            <Label title="Needs you" count={asking.length} />
            {asking.map((t) => (
              <Row key={t.id} t={t} line={asks(t)} strong />
            ))}
          </>
        )}
        {working.length > 0 && (
          <>
            <Label title="Working" count={working.length} />
            {working.map((t) => (
              <Row key={t.id} t={t} line={<PlanLine t={t} />} />
            ))}
          </>
        )}
        {done.length > 0 && (
          <>
            <Label title="Done" count={done.length} />
            {(more ? done : done.slice(0, 5)).map((t) => (
              <Row key={t.id} t={t} line={t.latest || stateLine(t)} />
            ))}
            {done.length > 5 && !more && (
              <button
                type="button"
                className="ovmore"
                onClick={() => setMore(true)}
                data-testid="overview-more-done"
              >
                {done.length - 5} more
              </button>
            )}
          </>
        )}
      </div>
    </>
  );
}
