import { Icon } from "@app/ui";
import type { ReactNode } from "react";
import { navigate } from "../lib/router.ts";

/** A message the coordinator sent a thread, or a thread sent the coordinator, on the sender's side (design system
 * 62): one quiet line, "Sent to Fix currency", with the message's first words, that opens in place to the whole
 * message. Where it arrives it is a bubble (67). */
export function RelayRow({
  thread,
  title,
  gist,
  children,
}: {
  /** The thread on the other end; empty when it is the coordinator. */
  thread: string;
  title: string;
  gist: string;
  children: ReactNode;
}) {
  const who = thread ? title || "Thread" : "the coordinator";
  return (
    <details className="relay" data-testid="relay-sent">
      <summary>
        <span className="relay-way" aria-hidden="true">
          {"\u2197"}
        </span>
        <span>
          Sent to <b>{who}</b>
        </span>
        <span className="relay-gist">{gist}</span>
        <span className="relay-turn">
          <Icon name="chevR" size="xs" />
        </span>
      </summary>
      <div className="relay-body" data-testid="relay-body">
        {children}
        {thread && (
          <div>
            <button type="button" className="relay-open" onClick={() => navigate(`/t/${thread}`)}>
              Open thread
            </button>
          </div>
        )}
      </div>
    </details>
  );
}
