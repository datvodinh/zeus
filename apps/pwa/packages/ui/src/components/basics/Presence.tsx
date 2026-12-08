import { cx } from "../../lib/cx.ts";

export type PresenceMode = "think" | "tool" | "send" | "wait" | "ask" | "offline";

/** Three dots: the one way the app says something is in progress. Nothing spins. */
export function Dots({
  mode = "think",
  small,
  testId,
}: {
  mode?: PresenceMode;
  small?: boolean;
  testId?: string;
}) {
  return (
    <span
      className={cx("dots", small && "sm")}
      data-mode={mode}
      data-testid={testId}
      role="img"
      aria-label="Working"
    >
      <i />
      <i />
      <i />
    </span>
  );
}

/**
 * The presence bubble (design system 63): one soft capsule at the end of an agent's turn, the same height in every
 * state. Thinking is the dots alone; words join them only when they say something the dots cannot.
 */
export function Presence({ mode, label = "" }: { mode: PresenceMode; label?: string }) {
  return (
    <div className="presence" data-mode={mode} data-testid="presence" role="status">
      <Dots mode={mode} />
      {label && <span className="plabel">{label}</span>}
    </div>
  );
}
