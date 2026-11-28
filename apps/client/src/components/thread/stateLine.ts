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
