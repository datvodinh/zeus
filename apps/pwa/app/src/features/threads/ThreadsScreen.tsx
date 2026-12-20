import type { ArtifactVm, ThreadVm } from "@app/client";
import { type ReactNode, useContext, useState } from "react";
import { ArtifactChip, ArtifactsRow } from "../../components/artifacts/index.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { Mochi } from "../../components/mochi/Mochi.tsx";
import { PlanLine } from "../../components/thread/PlanLine.tsx";
import { stateLine } from "../../components/thread/stateLine.ts";
import { ThreadIcon } from "../../components/thread/ThreadIcon.tsx";
import { threadMenu } from "../../feed/actions/threadMenu.tsx";
import { ClientContext, useView } from "../../hooks/useClient.ts";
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

const none: ArtifactVm[] = [];

function Row({
  t,
  line,
  strong,
  made = none,
}: {
  t: ThreadVm;
  line: ReactNode;
  strong?: boolean;
  /** What the thread published: a chip each, which opens it. */
  made?: ArtifactVm[];
}) {
  const c = useContext(ClientContext);
  // A right-click or a hold opens the thread's menu, as on its link in the chat.
  const hold = useHold(() => (c ? threadMenu(c, t.id, t) : null));
  const row = (
    <button
      {...hold}
      type="button"
      className="ovrow"
      onClick={() => navigate(`/t/${t.id}`)}
      data-testid="thread-card"
    >
      <span className="ovmark">
        <ThreadIcon t={t} />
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
  if (!made.length) return row;
  return (
    <div data-testid="thread-with-artifacts">
      {row}
      <div className="ovchips">
        {made.map((a) => (
          <ArtifactChip key={a.name} a={a} />
        ))}
      </div>
    </div>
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

/** The Overview's Threads tab (design system v2.1, as the iPhone and the Mac draw it): the project's artifacts, then
 * Needs you, Working, the latest five of Done and "N more". Text rows: the thread's icon, the title and the time, the
 * line under it; a thread that published an artifact carries its chips. */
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
  const made = (t: ThreadVm) => chat.artifacts.filter((a) => a.thread === t.id);
  const asks = (t: ThreadVm) => {
    const q = asked.get(t.id);
    const prompt = q?.items[0]?.prompt;
    if (!q || !prompt) return stateLine(t);
    return q.from === "policy" ? `Allow “${prompt}”?` : prompt;
  };
  return (
    <div className="ovlist" data-testid="threads-grid">
      <ArtifactsRow project={project} artifacts={chat.artifacts} />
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
            <Row key={t.id} t={t} line={asks(t)} strong made={made(t)} />
          ))}
        </>
      )}
      {working.length > 0 && (
        <>
          <Label title="Working" count={working.length} />
          {working.map((t) => (
            <Row key={t.id} t={t} line={<PlanLine t={t} />} made={made(t)} />
          ))}
        </>
      )}
      {done.length > 0 && (
        <>
          <Label title="Done" count={done.length} />
          {(more ? done : done.slice(0, 5)).map((t) => (
            <Row key={t.id} t={t} line={t.latest || stateLine(t)} made={made(t)} />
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
  );
}
