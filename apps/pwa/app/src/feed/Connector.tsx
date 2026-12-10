import type { ThreadVm } from "@app/client";
import { useContext } from "react";
import { useHold } from "../components/menu/useHold.ts";
import { ClientContext } from "../hooks/useClient.ts";
import { clock } from "../lib/format.ts";
import { navigate } from "../lib/router.ts";
import { threadMenu } from "./actions/threadMenu.tsx";

/** The line above a thread's post (design system v3.4): a curve up to its title and time, "asks" while it asks. A
 * click opens the thread; a right-click or a hold peeks at it, with Open, Resolve and Stop. */
export function Connector({
  thread,
  title,
  meta,
  asking = false,
  testId = "connector",
  t,
}: {
  thread: string;
  /** The thread, when the feed has it: its peek. */
  t?: ThreadVm;
  title: string;
  meta: string;
  asking?: boolean;
  testId?: string;
}) {
  const c = useContext(ClientContext);
  const hold = useHold(() => (c && thread ? threadMenu(c, thread, t) : null));
  return (
    <button
      {...hold}
      type="button"
      className={asking ? "connector asking" : "connector"}
      onClick={() => thread && navigate(`/t/${thread}`)}
      aria-label={asking ? `${title}, needs you` : `${title}, ${meta}`}
      data-testid={testId}
    >
      <svg className="ccurve" width="22" height="14" viewBox="0 0 22 14" aria-hidden>
        <path d="M1 13 V11 a10 10 0 0 1 10 -10 h10" />
      </svg>
      {asking && <i className="sneeds" />}
      <b>{asking ? `${title} asks` : title}</b>
      <span>{meta}</span>
    </button>
  );
}

/** A thread the coordinator started or moved, as one connector line (the Mac's and iPhone's ThreadLine). */
export function ThreadLine({ t }: { t: ThreadVm }) {
  const meta =
    t.state === "working"
      ? "working"
      : t.state === "needs_you"
        ? "now"
        : t.state === "done" || t.state === "review_ready"
          ? clock(t.updatedMs)
          : t.state;
  return (
    <Connector
      thread={t.id}
      title={t.title}
      meta={meta}
      asking={t.state === "needs_you"}
      testId="thread-chip"
      t={t}
    />
  );
}
