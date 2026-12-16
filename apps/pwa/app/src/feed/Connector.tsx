import type { ThreadVm } from "@app/client";
import { Dots, Icon } from "@app/ui";
import { useContext } from "react";
import { useHold } from "../components/menu/useHold.ts";
import { ClientContext } from "../hooks/useClient.ts";
import { clock } from "../lib/format.ts";
import { navigate } from "../lib/router.ts";
import { threadMenu } from "./actions/threadMenu.tsx";

/** The line above a thread's post (design system v3.4): a curve up to its title and time, "asks" while it asks. A
 * click opens the thread; a right-click or a hold peeks at it. Hung, it sits under the coordinator's bubble that
 * started the thread (67): the curve comes down into it, its state leads the title and the meta sits at the far edge. */
export function Connector({
  thread,
  title,
  meta,
  asking = false,
  testId = "connector",
  t,
  hung,
}: {
  thread: string;
  /** The thread, when the feed has it: its peek. */
  t?: ThreadVm;
  title: string;
  meta: string;
  asking?: boolean;
  testId?: string;
  hung?: "running" | "done" | "other";
}) {
  const c = useContext(ClientContext);
  const hold = useHold(() => (c && thread ? threadMenu(c, thread, t) : null));
  return (
    <button
      {...hold}
      type="button"
      className={`connector${asking ? " asking" : ""}${hung ? " hung" : ""}`}
      onClick={() => thread && navigate(`/t/${thread}`)}
      aria-label={asking ? `${title}, needs you` : `${title}, ${meta}`}
      data-testid={testId}
    >
      <svg className="ccurve" width="22" height="14" viewBox="0 0 22 14" aria-hidden>
        <path d={hung ? "M1 0 V3 a10 10 0 0 0 10 10 h10" : "M1 13 V11 a10 10 0 0 1 10 -10 h10"} />
      </svg>
      {asking && <i className="sneeds" />}
      {!asking && hung === "running" && <i className="sworking" />}
      {!asking && hung === "done" && <Icon name="check" size="xs" />}
      <b>{asking ? `${title} asks` : title}</b>
      {hung === "running" && !asking ? <Dots small /> : <span>{meta}</span>}
    </button>
  );
}

/** What every place writes for a thread at rest: "Done · 10:48", whatever its plan says. */
export const doneWords = (t: ThreadVm) => `Done \u00b7 ${clock(t.updatedMs)}`;

/** A thread the coordinator started or moved, as one connector line (the Mac's and iPhone's ThreadLine). Right
 * under the coordinator's message that started it, the line hangs from that bubble. */
export function ThreadLine({ t, hung = false }: { t: ThreadVm; hung?: boolean }) {
  const meta = t.rested
    ? doneWords(t)
    : t.state === "working"
      ? "working"
      : t.state === "needs_you"
        ? "now"
        : t.state;
  const state = t.rested ? "done" : t.state === "working" && t.active ? "running" : "other";
  return (
    <Connector
      thread={t.id}
      title={t.title}
      meta={meta}
      asking={t.state === "needs_you"}
      testId="thread-chip"
      t={t}
      hung={hung ? state : undefined}
    />
  );
}
