import type { Schedule, ScheduleRun } from "@app/protocol";

export const notifyWord: Record<string, string> = {
  always: "Always",
  on_failure: "On failure",
  never: "Never",
  digest: "Digest",
};

function duration(r: ScheduleRun) {
  const ms = Number(r.endedMs) - Number(r.startedMs);
  if (!r.endedMs || ms <= 0) return "";
  const s = Math.round(ms / 1000);
  return s < 60 ? `${s}s` : `${Math.round(s / 60)} min`;
}

export function runResult(r: ScheduleRun) {
  const st =
    {
      succeeded: "Succeeded",
      failed: "Failed",
      running: "Running",
      missed: "Missed",
      skipped: "Skipped",
      canceled: "Canceled",
      timed_out: "Timed out",
    }[r.state] ?? r.state;
  const extra = r.state === "failed" || r.state === "timed_out" ? `exit ${r.exitCode}` : duration(r);
  return [st, extra].filter(Boolean).join(" · ");
}

export function lastWord(s: Schedule) {
  if (s.state === "paused") return "Paused";
  if (s.state === "pending_approval") return "Waiting for approval";
  return (
    { succeeded: "Succeeded", failed: "Failed", running: "Running", missed: "Missed" }[s.lastState] ?? ""
  );
}
