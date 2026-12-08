import type { ThreadVm } from "@app/client";
import { clock } from "../lib/format.ts";
import { navigate } from "../lib/router.ts";

/**
 * The line above a thread's post in the project chat (design system v3.4): a curve from the post up to the thread's
 * title and its time, in the accent square and "asks" while it asks. A click opens the thread.
 */
export function Connector({
  thread,
  title,
  meta,
  asking = false,
  testId = "connector",
}: {
  thread: string;
  title: string;
  meta: string;
  asking?: boolean;
  testId?: string;
}) {
  return (
    <button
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
    />
  );
}
