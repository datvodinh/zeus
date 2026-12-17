import type { ReactNode } from "react";
import { navigate } from "../lib/router.ts";
import { relayLines } from "./briefFold.ts";
import { Fold } from "./Fold.tsx";

/** A message the coordinator sent a thread, or a thread sent the coordinator, on the sender's side (design system
 * 68): a gray bubble labelled "To Fix currency" with the message in the second text tone, two lines of it and then
 * Show more. The label opens the thread. Where the message arrives it is a bubble too (67). */
export function RelayRow({
  thread,
  title,
  children,
}: {
  /** The thread on the other end; empty when it is the coordinator. */
  thread: string;
  title: string;
  children: ReactNode;
}) {
  const who = thread ? title || "Thread" : "the coordinator";
  const to = (
    <>
      <span className="relay-way" aria-hidden="true">
        {"↗"}
      </span>
      <span className="relay-who">
        To <b>{who}</b>
      </span>
    </>
  );
  return (
    <div className="cbub relay" data-testid="relay-sent">
      {thread ? (
        <button
          type="button"
          className="cbub-label relay-to"
          onClick={() => navigate(`/t/${thread}`)}
          data-testid="relay-open"
        >
          {to}
        </button>
      ) : (
        <div className="cbub-label relay-to">{to}</div>
      )}
      <Fold lines={relayLines} className="ctext relay-text" testId="relay-body" moreId="relay-more">
        {children}
      </Fold>
    </div>
  );
}
