import type { ThreadVm } from "@app/client";
import { Icon } from "@app/ui";

export type MarkKind =
  | "running"
  | "needsYou"
  | "scheduled"
  | "done"
  | "paused"
  | "offline"
  | "failed"
  | "none";

/** A thread's status shape (design system, Status): a word always goes with one, never color alone. */
export function markOf(t: ThreadVm): MarkKind {
  switch (t.state) {
    case "working":
      return t.active ? "running" : "none";
    case "needs_you":
      return "needsYou";
    case "done":
    case "review_ready":
      return "done";
    case "failed":
      return "failed";
    case "paused":
      return "paused";
    default:
      return "none";
  }
}

/**
 * The status shapes: running is a pulsing dot, needs you a rounded square in the accent, then clock, check, pause,
 * a ring for offline and the only red, a circled × for failed. 14 square.
 */
export function Mark({ kind }: { kind: MarkKind }) {
  if (kind === "none") return null;
  return (
    <span className={`mark mk-${kind}`} aria-hidden>
      {kind === "scheduled" && <Icon name="clock" size="xs" />}
      {kind === "done" && <Icon name="check" size="xs" />}
      {kind === "paused" && <Icon name="pause" size="xs" />}
      {kind === "failed" && <Icon name="x" size="xs" />}
    </span>
  );
}
