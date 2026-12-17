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

/** The status shapes of everything but a thread, which has its icon (`ThreadIcon`): a pulsing dot for running, a
 * rounded square in the accent for needs you, then clock, check, pause, a ring and a circled ×. 14 square, and a
 * word always goes with one. */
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
