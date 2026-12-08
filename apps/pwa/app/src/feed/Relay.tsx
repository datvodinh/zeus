import { Icon } from "@app/ui";
import type { ReactNode } from "react";
import { navigate } from "../lib/router.ts";

/**
 * A message between the coordinator and a thread (design system 62): one quiet line, "Sent to Fix currency" or
 * "From the coordinator", with the message's first words. It opens in place to the whole message.
 */
export function RelayRow({
  sent,
  thread,
  title,
  gist,
  children,
}: {
  /** True on the sender's side. */
  sent: boolean;
  /** The thread on the other end; empty when it is the coordinator. */
  thread: string;
  title: string;
  gist: string;
  children: ReactNode;
}) {
  const who = thread ? title || "Thread" : "the coordinator";
  return (
    <details className="relay" data-testid={sent ? "relay-sent" : "relay-received"}>
      <summary>
        <span className="relay-way" aria-hidden="true">
          {sent ? "\u2197" : "\u2199"}
        </span>
        <span>
          {sent ? "Sent to " : "From "}
          <b>{who}</b>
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
