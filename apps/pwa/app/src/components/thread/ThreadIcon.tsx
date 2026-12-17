import type { ThreadVm } from "@app/client";
import { Icon } from "@app/ui";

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

/** A thread's icon wherever it is named (design system 68): the app's message icon alone, in the color of the words
 * around it. No disc and no hue (Dat, 2026-12-17: "just icon", "no color", "just theme color"): the words beside it
 * say the state, which the icon only names for a screen reader, and it pulses while a turn runs. */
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
      className={`tic${small ? " s" : ""}${live ? " live" : ""}`}
      role="img"
      aria-label={said[look]}
      data-look={look}
    >
      <Icon name="chat" />
    </span>
  );
}
