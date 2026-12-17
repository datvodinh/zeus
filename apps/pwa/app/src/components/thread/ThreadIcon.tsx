import type { ThreadVm } from "@app/client";

/** What a thread's icon says. Paused, or a thread this place does not know, is idle. */
export type ThreadLook = "working" | "needs" | "done" | "failed" | "idle";

export function lookOf(t?: ThreadVm): ThreadLook {
  if (!t) return "idle";
  if (t.state === "failed") return "failed";
  if (t.state === "needs_you") return "needs";
  if (t.rested || t.state === "done" || t.state === "review_ready") return "done";
  return t.state === "paused" ? "idle" : "working";
}

const said: Record<ThreadLook, string> = {
  working: "Working",
  needs: "Needs you",
  done: "Done",
  failed: "Failed",
  idle: "Paused",
};

/** A thread's icon wherever it is named (design system 68): a message bubble on a disc whose color is the thread's
 * state. Blue works (and pulses while a turn runs), the accent needs you, green is done, red failed, gray is paused.
 * 20 in a pill, 16 in a label. The one place the apps use hue for a state, so a word always says it too. */
export function ThreadIcon({
  t,
  look = lookOf(t),
  small = false,
}: {
  t?: ThreadVm;
  look?: ThreadLook;
  small?: boolean;
}) {
  const live = look === "working" && !!t?.active;
  return (
    <span
      className={`tic tic-${look}${small ? " s" : ""}${live ? " live" : ""}`}
      role="img"
      aria-label={said[look]}
      data-look={look}
    >
      <svg viewBox="0 0 12 12" aria-hidden="true">
        <path d="M4.3 2.4h3.4a2.5 2.5 0 0 1 2.5 2.5v1a2.5 2.5 0 0 1-2.5 2.5H5.9L3.3 10.3 3.5 8.2A2.5 2.5 0 0 1 1.8 5.9v-1a2.5 2.5 0 0 1 2.5-2.5z" />
      </svg>
    </span>
  );
}
