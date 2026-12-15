// The end of a feed while its agent works: the presence bubble (design system 63).
import type { Item, ThreadVm } from "@app/client";
import { Presence, type PresenceMode } from "@app/ui";
import { bookkeeping } from "./calls/group.ts";

type State = { mode: PresenceMode; label: string } | null;

/** What the bubble shows, from the newest item: the chat's running step, where a message is going, or the dots alone. */
export function presenceOf(items: Item[], thread: ThreadVm | null | undefined, working: boolean): State {
  const last = items.at(-1);
  if (
    thread
      ? thread.state === "needs_you"
      : !working && last?.type === "question" && last.question.state === "open"
  )
    return { mode: "ask", label: "Waiting for you" };
  const busy = thread ? thread.active && thread.state === "working" : working;
  if (!busy) return null;
  if (last?.type === "tool" && (last.status === "pending" || last.status === "in_progress")) {
    if (bookkeeping(last)) return { mode: "think", label: "" };
    // A thread's own line names the call that runs.
    return thread ? null : { mode: "tool", label: last.title || last.native };
  }
  if (last?.type === "relay")
    return {
      mode: "send",
      label: `To ${last.thread ? last.threadTitle || "the thread" : "the coordinator"}`,
    };
  // Words are arriving: they are the sign.
  if (last?.type === "agent" || (last?.type === "message" && last.author === "coordinator" && !thread))
    return null;
  return { mode: "think", label: "" };
}

export function FeedTail({
  items,
  thread,
  working,
}: {
  items: Item[];
  thread?: ThreadVm | null;
  working: boolean;
}) {
  const s = presenceOf(items, thread, working);
  return s && <Presence mode={s.mode} label={s.label} />;
}
