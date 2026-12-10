import type { ThreadVm } from "@app/client";

export function stateLine(t: ThreadVm): string {
  if (t.scheduleLabel && (t.state === "done" || t.state === "review_ready"))
    return `Scheduled · ${t.scheduleLabel}`;
  if (t.state === "paused" && t.reason) return `Paused · ${t.reason}`;
  if (t.state === "needs_you") return t.reason || "Needs you";
  if (t.state === "failed") return t.reason || "Failed";
  return (
    t.latest ||
    { working: "Working", review_ready: "Review ready", done: "Done", paused: "Paused" }[t.state as string] ||
    ""
  );
}

/** "2/5" and the step's words while a thread works through its plan; null otherwise, as the Apple apps' rows. */
export function planOf(t: ThreadVm): { count: string; step: string } | null {
  if (t.state !== "working" || t.planTotal <= 0) return null;
  return { count: `${t.planNow}/${t.planTotal}`, step: t.planStep || stateLine(t) };
}
