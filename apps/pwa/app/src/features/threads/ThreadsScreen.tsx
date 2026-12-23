import type { ThreadVm } from "@app/client";
import { Button } from "@app/ui";
import { useState } from "react";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { type Is, stateOf } from "../../components/thread/state.ts";
import { ThreadRow } from "../../components/thread/ThreadRow.tsx";
import { threadMenu } from "../../feed/actions/threadMenu.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useLook } from "../../hooks/useLook.ts";

const SHOWN = 20;
const order: Record<Is, number> = { asks: 0, failed: 1, busy: 2, waits: 2, paused: 3, done: 4 };

export function ThreadsScreen({ project }: { project: string }) {
  const c = useClient();
  const chat = useView([`chat:${project}`], (x) => x.core.chat(project));
  const look = useLook(project);
  const [all, setAll] = useState(false);
  const asked = new Set(
    chat.items.flatMap((i) =>
      i.type === "question" && i.question.state === "open" ? [i.question.thread] : [],
    ),
  );
  const rank = (t: ThreadVm) => order[stateOf(t, asked.has(t.id))];
  const threads = chat.threads.toSorted((a, b) => rank(a) - rank(b) || b.updatedMs - a.updatedMs);
  const open = threads.filter((t) => rank(t) < order.done);
  const done = threads.slice(open.length);
  const row = (t: ThreadVm) => (
    <ThreadRow key={t.id} t={t} asked={asked.has(t.id)} menu={() => threadMenu(c, t.id, t)} />
  );
  if (chat.loaded && threads.length === 0)
    return <Nothing look={look} item="pencil" words="No threads yet" testId="threads-empty" />;
  return (
    <div className="bare" data-testid="threads-grid">
      {open.map(row)}
      {done.length > 0 && open.length > 0 && <h2 className="sec">Done</h2>}
      {(all ? done : done.slice(0, SHOWN)).map(row)}
      {done.length > SHOWN && !all && (
        <div className="allbtn">
          <Button wide onClick={() => setAll(true)} testId="overview-more-done">
            Show All
          </Button>
        </div>
      )}
    </div>
  );
}
